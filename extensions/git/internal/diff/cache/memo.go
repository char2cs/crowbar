package cache

type memo[V any] struct {
	size    func(value V) int
	entries map[Key]entry[V]
	order   []Key
	held    int
}

func New[V any](size func(value V) int) Cache[V] {
	return &memo[V]{size: size, entries: map[Key]entry[V]{}}
}

func (c *memo[V]) Get(
	key Key,
	load func(key Key) (V, error),
) (
	value V,
	err error,
) {
	if cached, found := c.entries[key]; found {
		return cached.value, nil
	}
	value, err = load(key)
	if err != nil {
		return value, err
	}
	c.store(key, entry[V]{value: value, size: c.size(value) + len(key.Dir) + len(key.Ref) + len(key.Head)})
	return value, nil
}

func (c *memo[V]) store(
	key Key,
	loaded entry[V],
) {
	if loaded.size > MostBytes {
		return
	}
	for c.held+loaded.size > MostBytes {
		c.forgetOldest()
	}
	c.entries[key] = loaded
	c.order = append(c.order, key)
	c.held += loaded.size
}

func (c *memo[V]) forgetOldest() {
	oldest := c.order[0]
	c.order = c.order[1:]
	c.held -= c.entries[oldest].size
	delete(c.entries, oldest)
}
