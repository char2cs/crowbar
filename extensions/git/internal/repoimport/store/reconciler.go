package store

type Reconciler interface {
	Revisit(space, key string) error
}
