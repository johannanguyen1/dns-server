package main

import (
	"fmt"
	"os"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
	"github.com/brown-cs1680-s26/final-womeninstem/internal/server"
	"github.com/miekg/dns"
)

func main() {
	resolver := resolver.NewResolver()
	server := server.NewServer(resolver)

	// if arguments are provided, run as CLI tool
	if len(os.Args) > 1 {
		domain := os.Args[1]
		records, err := server.ResolveIterative(domain, dns.TypeA)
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
	server.Run()
}
