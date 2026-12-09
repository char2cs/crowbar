package branchout

type Locks interface {
	Locked(owner string) (
		locked bool,
		err error,
	)
}
