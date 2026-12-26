package store

type Tx[T any, K comparable] = interface {
	Reader[T, K]
	Writer[T, K]
	Native() any
}
