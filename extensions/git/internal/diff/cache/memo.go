package cache

type memo[V any] struct {
	entries map[Key]V
	order   []Key
}

func (c *memo[V]) Get(
	key Key,
	load func(key Key) (V, error),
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

func (c *memo[V]) store(
	key Key,
	value V,
) {
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = value
	for len(c.order) > cacheEntries {
		delete(c.entries, c.order[0])
		c.order = c.order[1:]
	}
}

func New[V any]() Cache[V] {
	return &memo[V]{entries: make(map[Key]V, cacheEntries)}
}
