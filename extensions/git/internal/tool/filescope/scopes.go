package filescope

type Scopes interface {
	Scope(
		space string,
		owner string,
	) (
		scope Scope,
		err error,
	)
}
