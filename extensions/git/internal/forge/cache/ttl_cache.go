package cache

import "time"

type TtlCache[V any] interface {
	Get(key string) (
		value V,
		found bool,
	)
	Put(
		key string,
		value V,
		ttl time.Duration,
	)
}
