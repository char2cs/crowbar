package cache

type entry[V any] struct {
	value V
	size  int
}
