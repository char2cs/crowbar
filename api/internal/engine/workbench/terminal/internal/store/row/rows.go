package row

type Rows[T any] interface {
	Finder[T]
	Writer[T]
}
