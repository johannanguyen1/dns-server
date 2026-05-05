package main

import (
	"os"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
	"github.com/brown-cs1680-s26/final-womeninstem/internal/server"
)

func main() {
	resolver := resolver.NewResolver()
	server := server.NewServer(resolver)

	// if arguments are provided, run as CLI tool
	if len(os.Args) > 1 {
		domain := os.Args[1]
		server.RunAsCLI(domain)
	}

	// Otherwise, run as UDP Server
	server.Run()
}
