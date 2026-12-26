package cache

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
)

const (
	DetectTTL    = 5 * time.Minute
	ProtectedTTL = 5 * time.Minute
	Capacity     = 256
)

type clockCache[V any] struct {
	clock    port.Clock
	capacity int
	entries  map[string]ttlEntry[V]
}

func NewTTLCache[V any](
	clock port.Clock,
	capacity int,
) TtlCache[V] {
	return &clockCache[V]{clock: clock, capacity: capacity, entries: map[string]ttlEntry[V]{}}
}

func (c *clockCache[V]) Get(key string) (
	value V,
	found bool,
) {
	entry, found := c.entries[key]
	if !found || !c.clock.Now().Before(entry.expires) {
		return value, false
	}
	return entry.value, true
}

func (c *clockCache[V]) Put(
	key string,
	value V,
	ttl time.Duration,
) {
	if len(c.entries) >= c.capacity {
		c.evict()
	}
	c.entries[key] = ttlEntry[V]{value: value, expires: c.clock.Now().Add(ttl)}
}

func (c *clockCache[V]) evict() {
	now := c.clock.Now()
	for key, entry := range c.entries {
		if !now.Before(entry.expires) {
			delete(c.entries, key)
		}
	}
	if len(c.entries) >= c.capacity {
		clear(c.entries)
	}
}
