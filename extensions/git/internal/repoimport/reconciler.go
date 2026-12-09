package repoimport

type Reconciler interface {
	Reconcile(space string) error
}
