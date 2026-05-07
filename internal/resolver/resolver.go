// 	PHASE 1

package resolver

import (
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

const (
	RootServer = "198.41.0.4:53" // a.root-servers.net
	// CAN add more root servers here like root_hints.go
)

type Resolver struct {
	mu    sync.RWMutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	Records    []dns.RR  // RR = resource record
	Expiration time.Time // TTL
}

func NewResolver() *Resolver {
	resolver := &Resolver{
		cache: make(map[string]cacheEntry),
	}

	return resolver
}

func (r *Resolver) GetFromCache(domain string, qtype uint16) ([]dns.RR, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := fmt.Sprintf("%s:%d", strings.ToLower(domain), qtype)
	entry, found := r.cache[key]
	if !found || time.Now().After(entry.Expiration) {
		if found {
			r.mu.RUnlock()
			// use write lock
			r.mu.Lock()
			delete(r.cache, key)
			r.mu.Unlock()
			r.mu.RLock()
		}
		return nil, false
	}

	// show the records counting down
	remainingTTL := uint32(time.Until(entry.Expiration).Seconds())
	copied := make([]dns.RR, len(entry.Records))
	for i, rr := range entry.Records {
		copied[i] = dns.Copy(rr)
		copied[i].Header().Ttl = remainingTTL
	}

	return copied, true
}

func (r *Resolver) AddToCache(domain string, qtype uint16, records []dns.RR) {
	if len(records) == 0 {
		return
	}
	// use the lowest TTL among records for the cache duration
	minTTL := records[0].Header().Ttl
	for _, r := range records {
		if r.Header().Ttl < minTTL {
			minTTL = r.Header().Ttl
		}
	}
	key := fmt.Sprintf("%s:%d", strings.ToLower(domain), qtype)

	r.mu.Lock()
	defer r.mu.Unlock()

	r.cache[key] = cacheEntry{
		Records:    records,
		Expiration: time.Now().Add(time.Duration(minTTL) * time.Second),
	}
}

func (r *Resolver) ResolveIterativeFR(domain string, qtype uint16) ([]dns.RR, []dns.RR, []dns.RR, int) {
	if records, found := r.GetFromCache(domain, qtype); found {
		return records, nil, nil, dns.RcodeSuccess
	}

	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(domain), qtype)
	m.RecursionDesired = false

	c := new(dns.Client)
	c.Timeout = 2 * time.Second

	in, _, err := c.Exchange(m, RootServer)
	if err != nil {
		log.Printf("[FR] Exchange error: %v", err)
		return nil, nil, nil, dns.RcodeServerFailure
	}

	log.Printf("[FR] Rcode: %d, Answer: %d, Ns: %d, Extra: %d", in.Rcode, len(in.Answer), len(in.Ns), len(in.Extra))

	if in.Rcode == dns.RcodeNameError {
		return nil, nil, nil, dns.RcodeNameError
	}

	if len(in.Answer) > 0 {
		r.AddToCache(domain, qtype, in.Answer)
		return in.Answer, nil, nil, dns.RcodeSuccess
	}

	if dns.CountLabel(dns.Fqdn(domain)) == 1 && len(in.Ns) > 0 {
		r.AddToCache(domain, qtype, in.Ns)
		return nil, in.Ns, in.Extra, dns.RcodeSuccess
	}

	return nil, nil, nil, dns.RcodeRefused
}

func (r *Resolver) ResolveIterative(domain string, qtype uint16) ([]dns.RR, error) { // rename resolverecursive
	// 1. check cache
	if cached, found := r.GetFromCache(domain, qtype); found {
		log.Printf("[CACHE] Hit for %s (Type %d)", domain, qtype)
		return cached, nil
	}

	currentNS := RootServer
	for {
		log.Printf("[QUERY] Asking %s for %s (Type %d)", currentNS, domain, qtype)
		m := new(dns.Msg)
		m.SetQuestion(dns.Fqdn(domain), qtype)
		m.RecursionDesired = false // iterative query

		c := new(dns.Client)
		c.Timeout = 2 * time.Second // TODO: do i need this?
		in, _, err := c.Exchange(m, currentNS)
		if err != nil {
			return nil, err
		}
		if in.Rcode == dns.RcodeNameError { 
			return nil, fmt.Errorf("NXDOMAIN: %s does not exist", domain)
		}	

		// success case
		if len(in.Answer) > 0 {
			// if answer only has cname, resolve it
			for _, rr := range in.Answer {
				if cname, ok := rr.(*dns.CNAME); ok {
					log.Printf("[CNAME] Following %s -> %s", domain, cname.Target)
					cnameRecords, err := r.ResolveIterative(cname.Target, qtype)
					if err == nil {
						in.Answer = append(in.Answer, cnameRecords...)
					}
				}
			}

			r.AddToCache(domain, qtype, in.Answer)
			log.Printf("[SUCCESS]")
			return in.Answer, nil
		}

		// referral logic (glue records)
		// we still look for TypeA glue records to find the NEXT nameserver's IP,
		// regardless of what the original qtype was.
		foundNext := false
		nextNS, foundNext := r.findNextNS(in)
		if !foundNext {
			return nil, fmt.Errorf("could not find next nameserver for %s", domain)
		}
		currentNS = nextNS
	}
}

// checks the extra info to find next name server
func (r *Resolver) findNextNS(in *dns.Msg) (string, bool) {
	for _, extra := range in.Extra {
		// if we find an a record go there
		if a, ok := extra.(*dns.A); ok {
			log.Printf("[REFERRAL] Glue record found, next NS: %s", a.A.String())
			return net.JoinHostPort(a.A.String(), "53"), true
		}
	}

	// no A means no glue, resolve the name of the ns we got
	if len(in.Ns) > 0 {
		if ns, ok := in.Ns[0].(*dns.NS); ok {
			log.Printf("[REFERRAL] No glue, resolving NS hostname: %s", ns.Ns)
			nsIPs, err := r.ResolveIterative(ns.Ns, dns.TypeA)
			if err == nil && len(nsIPs) > 0 {
				if a, ok := nsIPs[0].(*dns.A); ok {
					return net.JoinHostPort(a.A.String(), "53"), true
				}
			}
		}
	}

	return "", false
}


func (r *Resolver) queryRootServer(domain string, qtype uint16) ([]dns.RR, []string, int) {
	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(domain), qtype)
	m.RecursionDesired = false

	c := new(dns.Client)
	c.Timeout = 2 * time.Second // arb

	in, _, err := c.Exchange(m, RootServer)
	if err != nil {
		return nil, nil, dns.RcodeServerFailure
	}

	if in.Rcode == dns.RcodeNameError {
		return nil, nil, dns.RcodeNameError
	}

	// direct answer 
	if len(in.Answer) > 0 {
		return in.Answer, nil, dns.RcodeSuccess
	}

	// extract referrals from authority section
	var referrals []string
	for _, rr := range in.Ns {
		if ns, ok := rr.(*dns.NS); ok {
			referrals = append(referrals, ns.Ns)
		}
	}

	if len(referrals) == 0 {
		return nil, nil, dns.RcodeServerFailure
	}

	return nil, referrals, dns.RcodeSuccess
}
