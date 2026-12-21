package row

type Tx[T any] = interface {
	Table[T]
	Native() any
}
