package store

type StoreTx[T any, K comparable] = interface {
	Store[T, K]
	StoreLister[T, K]
	Native() any
}
