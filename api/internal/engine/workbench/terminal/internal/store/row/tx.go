package row

type Tx[T any] = interface {
	Rows[T]
	Native() any
}
