package cache

import "time"

type ttlEntry[V any] struct {
	value   V
	expires time.Time
}
