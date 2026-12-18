package filescope

type Scopes interface {
	Scope(owner string) (
		scope Scope,
		err error,
	)
}
