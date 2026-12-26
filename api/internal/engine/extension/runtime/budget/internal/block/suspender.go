package block

type Suspender interface {
	Suspend(name string) (resume func())
}
