package terminal

type StoreTx[T any] = interface {
	StoreRows[T]
	Native() any
}
