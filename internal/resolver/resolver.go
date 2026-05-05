// 	PHASE 1

package resolver

import (
	"fmt"
	"strings"
	"time"

	"github.com/miekg/dns"
)

type Resolver struct {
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
	// resolver.Add()
	return resolver
}

func (r *Resolver) GetFromCache(domain string, qtype uint16) ([]dns.RR, bool) {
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
	r.cache[key] = cacheEntry{
		Records:    records,
		Expiration: time.Now().Add(time.Duration(minTTL) * time.Second),
	}
}
