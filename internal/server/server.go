package server

import (
	"fmt"
	"log"
	"strings"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
	"github.com/miekg/dns"
)

const (
	// address:port the server listens on
	ListenAddr = "127.0.0.1:53" // localhost:53

)

// server struct that holds a reference to the resolver. 
// exposes it over UDP as a DNS server
// separated from the resolver to improve modularity! made testing easier! 
type Server struct {
	resolver *resolver.Resolver
}

// constructor 
func NewServer(resolver *resolver.Resolver) *Server {
	return &Server{
		resolver: resolver,
	}
}

// UDP SERVER LOGIC
func (s *Server) HandleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
	// these prints were left in the demo video, and it fired on every query 
	// shouldn't have been there bc it was originally in Run()
	// log.Printf("Listening on %s (UDP)...", ListenAddr)
	// log.Printf("Try: dig @127.0.0.1 -p 53 google.com")

	m := new(dns.Msg)
	// handles transaction ID
	// SetReply copies the ID and the question from the incoming request
	// into the outgoing response
	m.SetReply(r)

	// going through and adding comments now, realized we forgot to add error handling. 
	// here it is from the go-dns docs but it is untested and will remain commented out. 
	// stretch goal: add TSIG support for secure updates and zone transfers
	
	// if r.IsTsig() != nil {
	// 	if w.TsigStatus() == nil {
	// 		// *Msg r has an TSIG record and it was validated
	// 		m.SetTsig("axfr.", dns.HmacSHA256, 300, time.Now().Unix())
	// 	} else {
	// 		// *Msg r has an TSIG records and it was not validated
	// 	}
	// }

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
			answer, authority, add, rcode := s.resolver.ResolveIterative(q.Name, q.Qtype)
			if rcode != dns.RcodeSuccess {
				log.Printf("[MISS] ResolveIterativeFR returned rcode %d", rcode)
				m.Rcode = rcode
				w.WriteMsg(m)
				return
			}
			m.Answer = answer // records that directly answer the query
			m.Ns = authority // ns records that point to the next level of authority
			m.Extra = add // glue A records for those ns hostnames 
			w.WriteMsg(m)
			return
		} else { // recursive path
			m.RecursionAvailable = true 
			answers, err := s.resolver.ResolveRecursive(q.Name, q.Qtype)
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

// starts the udp dns server
func (s *Server) Run() {
	// "." = root = everything
	dns.HandleFunc(".", s.HandleDNSRequest)

	server := &dns.Server{Addr: ListenAddr, Net: "udp"}

	log.Printf("Listening on %s (UDP)...", ListenAddr)
	log.Printf("Try: dig @127.0.0.1 -p 53 google.com")

	// dns.ListenAndServe() function is essentially a "while" loop that uses the 
	// net package to open a socket. 
	// basically, each incoming datagram to HandleDNSRequest is in its own new goroutine. 
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed :( to start server: %s", err)
	}
}

// helper function to run the resolver in CLI mode, for testing and demo purposes
func (s *Server) RunAsCLI(domain string) {
	records, err := s.resolver.ResolveRecursive(domain, dns.TypeA)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println("\n--- CLI Result ---")
	for _, r := range records {
		fmt.Println(r)
	}
}
