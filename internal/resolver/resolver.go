// 	PHASE 1

package resolver

import (
	"net/netip"
)

type Resolver struct {
	store map[string]netip.AddrPort // map website to IP address?
}

func NewResolver() *Resolver {
	resolver := &Resolver{
		store: make(map[string]netip.AddrPort),
	}

	// TODO : add all the root servers to the store?
	// resolver.Add()
	return resolver
}

func (r *Resolver) Add(name string, addr netip.AddrPort) {
	r.store[name] = addr
}

func (r *Resolver) Resolve(name string) (netip.AddrPort, bool) {
	addr, ok := r.store[name]
	return addr, ok
}
