package server

import (
	"fmt"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
)

type Server struct {
	resolver *resolver.Resolver
}

func NewServer(resolver *resolver.Resolver) *Server {
	return &Server{
		resolver: resolver,
	}
}

func (s *Server) Start(website string) {
	// PHASE 2 : resolve website from a client

	// PHASE 1: resolve website from root servers iteratively, recursively if not found
	println("Trying to resolve website: ", website)
	ipaddr, ok := s.resolver.Resolve(website)
	if ok != true {
		fmt.Println("Error resolving website")
		return
	}
	println("Resolved IP address: ", ipaddr.String())
}
