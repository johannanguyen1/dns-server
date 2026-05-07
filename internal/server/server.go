package server

import (
	"fmt"
	"log"
	"strings"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
	"github.com/miekg/dns"
)

const (
	ListenAddr = "127.0.0.1:53"
)

type Server struct {
	resolver *resolver.Resolver
}

func NewServer(resolver *resolver.Resolver) *Server {
	return &Server{
		resolver: resolver,
	}
}

// UDP SERVER LOGIC
func (s *Server) HandleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
	log.Printf("Listening on %s (UDP)...", ListenAddr)
	log.Printf("Try: dig @127.0.0.1 -p 53 google.com")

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
	log.Printf("[SERVER] Received request for %s (qtype: %d)", q.Name, q.Qtype)

	switch q.Qtype {
    case dns.TypeA, dns.TypeAAAA, dns.TypeHTTPS, dns.TypeNS, dns.TypeMX, dns.TypeTXT, dns.TypeCNAME: // supported qtypes
		if !m.RecursionDesired { // iterative path
			answer, authority, add, rcode := s.resolver.ResolveIterativeFR(q.Name, q.Qtype)
			if rcode != dns.RcodeSuccess {
				log.Printf("[MISS] ResolveIterativeFR returned rcode %d", rcode)
				m.Rcode = rcode
				w.WriteMsg(m)
				return
			}
			m.Answer = answer
			m.Ns = authority
			m.Extra = add
			w.WriteMsg(m)
			return
		} else { // recursive path
			m.RecursionAvailable = true 
			answers, err := s.resolver.ResolveIterative(q.Name, q.Qtype)
			if err != nil {
				log.Printf("[ERROR] %v", err)
				if strings.Contains(err.Error(), "NXDOMAIN") {
					m.Rcode = dns.RcodeNameError
				} else {
					m.Rcode = dns.RcodeServerFailure
				}
			} else {
				m.Answer = append(m.Answer, answers...)
			}
			w.WriteMsg(m)
		}
    default:
        // unknown type 
        m.Rcode = dns.RcodeSuccess
        w.WriteMsg(m)
        return
    }
}

func (s *Server) Run() {
	dns.HandleFunc(".", s.HandleDNSRequest)

	server := &dns.Server{Addr: ListenAddr, Net: "udp"}

	log.Printf("Listening on %s (UDP)...", ListenAddr)
	log.Printf("Try: dig @127.0.0.1 -p 53 google.com")

	// dns.ListenAndServe() function is essentially a "while" loop that uses the net package to open a socket
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %s", err)
	}
}

func (s *Server) RunAsCLI(domain string) {
	records, err := s.resolver.ResolveIterative(domain, dns.TypeA)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println("\n--- CLI Result ---")
	for _, r := range records {
		fmt.Println(r)
	}
}
