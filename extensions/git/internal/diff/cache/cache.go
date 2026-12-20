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

func New[V any]() Cache[V] {
	return &memo[V]{entries: make(map[Key]V, cacheEntries)}
}
