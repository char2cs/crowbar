package store

type AtomicRows[T any] interface {
	Table[T]
	Atomic[T]
}
