package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// CONFIGURATION
const (
	ListenAddr = "127.0.0.1:53"
	RootServer = "198.41.0.4:53" // a.root-servers.net
	// CAN add more root servers here like root_hints.go 
)

// CACHE
type cacheEntry struct {
	Records    []dns.RR // RR = 
	Expiration time.Time // TTL 
}

var cache = make(map[string]cacheEntry)

func getFromCache(domain string, qtype uint16) ([]dns.RR, bool) {
	key := fmt.Sprintf("%s:%d", strings.ToLower(domain), qtype)
	entry, found := cache[key]
	if !found || time.Now().After(entry.Expiration) {
		return nil, false
	}
	return entry.Records, true
}

func addToCache(domain string, qtype uint16, records []dns.RR) {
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
	cache[key] = cacheEntry{
		Records:    records,
		Expiration: time.Now().Add(time.Duration(minTTL) * time.Second),
	}
}

// ITERATIVE RESOLUTION 
func resolveIterative(domain string, qtype uint16) ([]dns.RR, error) {
	// 1. check cache 
	if cached, found := getFromCache(domain, qtype); found {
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
			addToCache(domain, qtype, in.Answer)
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

// UDP SERVER LOGIC
func handleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	// handles transaction ID
	// SetReply copies the ID and the question from the incoming request into the outgoing response
	m.SetReply(r)
	m.Compress = false

	if len(r.Question) == 0 {
		w.WriteMsg(m)
		return
	}

	q := r.Question[0]
	log.Printf("[SERVER] Received request for %s", q.Name)

	answers, err := resolveIterative(q.Name, q.Qtype)
	if err != nil {
		log.Printf("[ERROR] %v", err)
	} else {
		m.Answer = append(m.Answer, answers...)
	}

	w.WriteMsg(m)
}

func main() {
	// if arguments are provided, run as CLI tool
	if len(os.Args) > 1 {
		domain := os.Args[1]
		records, err := resolveIterative(domain, dns.TypeA)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Println("\n--- CLI Result ---")
		for _, r := range records {
			fmt.Println(r)
		}
		return
	}

	// Otherwise, run as UDP Server
	dns.HandleFunc(".", handleDNSRequest)
	server := &dns.Server{Addr: ListenAddr, Net: "udp"}
	
	log.Printf("Listening on %s (UDP)...", ListenAddr)
	log.Printf("Try: dig @127.0.0.1 -p 53 google.com")
	
	// dns.ListenAndServe() function is essentially a "while" loop that uses the net package to open a socket
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %s", err)
	}
}