package memory

type backendTx[T any, K comparable] struct {
	*Backend[T, K]
}

func (backendTx[T, K]) Native() any {
	return nil
}
