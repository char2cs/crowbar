package store

type Tx[T any, K comparable] = interface {
	Keyed[T, K]
	Lister[T, K]
	Native() any
}
