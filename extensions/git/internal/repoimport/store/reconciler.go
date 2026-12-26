package store

type Reconciler interface {
	ReconcileRepo(space, key string) error
	Refresh(space, key string) error
}
