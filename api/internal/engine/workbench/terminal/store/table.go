package store

type Table[T any] interface {
	Finder[T]
	Writer[T]
}
