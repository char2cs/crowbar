package terminal

type StoreAtomicRows[T any] interface {
	StoreRows[T]
	StoreAtomic[T]
}
