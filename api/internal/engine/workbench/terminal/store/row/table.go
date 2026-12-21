package row

type Table[T any] interface {
	Finder[T]
	Writer[T]
}
