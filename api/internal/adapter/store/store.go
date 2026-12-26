package store

type Store[T any, K comparable] interface {
	Reader[T, K]
	Writer[T, K]
	Atomic[T, K]
}
