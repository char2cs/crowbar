package row

type AtomicRows[T any] interface {
	Rows[T]
	Atomic[T]
}
