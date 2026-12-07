package terminal

type StoreRows[T any] interface {
	StoreFinder[T]
	StoreWriter[T]
}
