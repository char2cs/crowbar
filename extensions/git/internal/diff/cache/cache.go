package cache

const MostBytes = 6 << 20

type Cache[V any] interface {
	Get(
		key Key,
		load func(key Key) (V, error),
	) (
		value V,
		err error,
	)
}
