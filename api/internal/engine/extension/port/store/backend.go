package store

type Backend[T any, K comparable] interface {
	Keyed[T, K]
	Atomic[T, K]
}
