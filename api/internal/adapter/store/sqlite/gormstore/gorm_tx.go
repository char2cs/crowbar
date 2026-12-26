package gormstore

type gormTx[T any, K comparable] struct {
	gormStore[T, K]
}

func (t *gormTx[T, K]) Native() any {
	return t.db
}
