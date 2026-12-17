package repoimport

type Reconciler interface {
	ReconcileRepo(space string, key string) error
}
