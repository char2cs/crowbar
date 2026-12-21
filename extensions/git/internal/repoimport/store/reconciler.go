package store

type Reconciler interface {
	ReconcileRepo(space, key string) error
}
