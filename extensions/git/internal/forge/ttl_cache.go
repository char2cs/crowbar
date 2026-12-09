package forge

import "time"

const (
	detectTTL     = 5 * time.Minute
	detectMissTTL = time.Minute
	protectedTTL  = 5 * time.Minute
	cacheCapacity = 256
)

type ttlCache[V any] struct {
	clock    Clock
	capacity int
	entries  map[string]ttlEntry[V]
}

func newTTLCache[V any](
	clock Clock,
	capacity int,
) *ttlCache[V] {
	return &ttlCache[V]{clock: clock, capacity: capacity, entries: map[string]ttlEntry[V]{}}
}

func (c *ttlCache[V]) get(key string) (
	value V,
	found bool,
) {
	entry, found := c.entries[key]
	if !found || !c.clock.Now().Before(entry.expires) {
		return value, false
	}
	return entry.value, true
}

func (c *ttlCache[V]) put(
	key string,
	value V,
	ttl time.Duration,
) {
	if len(c.entries) >= c.capacity {
		c.evict()
	}
	c.entries[key] = ttlEntry[V]{value: value, expires: c.clock.Now().Add(ttl)}
}

func (c *ttlCache[V]) evict() {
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
