package cache

const cacheEntries = 32

type Cache[V any] interface {
	Get(
		key Key,
		load func(key Key) (V, error),
	) (
		value V,
		err error,
	)
}

type cache[V any] struct {
	entries map[Key]V
	order   []Key
}

func New[V any]() Cache[V] {
	return &cache[V]{entries: make(map[Key]V, cacheEntries)}
}

func (c *cache[V]) Get(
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

func (c *cache[V]) store(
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
