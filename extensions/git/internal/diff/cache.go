package diff

const cacheEntries = 32

type cache[V any] struct {
	entries map[cacheKey]V
	order   []cacheKey
}

func (c *cache[V]) get(
	key cacheKey,
	load func(key cacheKey) (V, error),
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

func (c *cache[V]) store(
	key cacheKey,
	value V,
) {
	if c.entries == nil {
		c.entries = make(map[cacheKey]V, cacheEntries)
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
