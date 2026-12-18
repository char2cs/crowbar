package cache

const cacheEntries = 32

type Cache[V any] struct {
	entries map[CacheKey]V
	order   []CacheKey
}

func (c *Cache[V]) Get(
	key CacheKey,
	load func(key CacheKey) (V, error),
) (
	value V,
	err error,
) {
	if cached, found := c.entries[key]; found {
		return cached, nil
	}
	value, err = load(key)
	if err != nil {
		return value, err
	}
	c.store(key, value)
	return value, nil
}

func (c *Cache[V]) store(
	key CacheKey,
	value V,
) {
	if c.entries == nil {
		c.entries = make(map[CacheKey]V, cacheEntries)
	}
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = value
	for len(c.order) > cacheEntries {
		delete(c.entries, c.order[0])
		c.order = c.order[1:]
	}
}
