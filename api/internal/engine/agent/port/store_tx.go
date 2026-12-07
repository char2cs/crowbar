package port

type StoreTx[T any, K comparable] interface {
	Store[T, K]
	Native() any
}
