package store

type Tx[T any] = interface {
	Table[T]
	Native() any
}
