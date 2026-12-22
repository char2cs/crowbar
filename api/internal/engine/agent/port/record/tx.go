package record

type Tx[T any, K comparable] = interface {
	Store[T, K]
	Lister[T, K]
	Native() any
}
