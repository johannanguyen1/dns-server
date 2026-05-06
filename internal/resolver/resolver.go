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
	Records    []dns.RR  // RR =
	Expiration time.Time // TTL
}

func NewResolver() *Resolver {
	resolver := &Resolver{
		cache: make(map[string]cacheEntry),
	}

	// TODO : add all the root servers to the cache?
	return resolver
}

func (r *Resolver) GetFromCache(domain string, qtype uint16) ([]dns.RR, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := fmt.Sprintf("%s:%d", strings.ToLower(domain), qtype)
	entry, found := r.cache[key]
	if !found || time.Now().After(entry.Expiration) {
		return nil, false
	}
	return entry.Records, true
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
func (r *Resolver) ResolveIterative(domain string, qtype uint16) ([]dns.RR, error) {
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

		// success case
		if len(in.Answer) > 0 {
			r.AddToCache(domain, qtype, in.Answer)
			log.Printf("[SUCCESS]")
			return in.Answer, nil
		}

		// referral logic (glue records)
		// we still look for TypeA glue records to find the NEXT nameserver's IP,
		// regardless of what the original qtype was.
		foundNext := false
		for _, extra := range in.Extra {
			if a, ok := extra.(*dns.A); ok {
				currentNS = net.JoinHostPort(a.A.String(), "53")
				foundNext = true
				break
			}
		}

		if !foundNext {
			if len(in.Ns) > 0 {
				log.Printf("[INFO] No glue found, referral chain paused at %s", currentNS)
			}
			return nil, fmt.Errorf("could not find next nameserver for %s", domain)
		}
	}
}
