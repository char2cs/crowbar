package filescope

type Scopes interface {
	Scope(
		space string,
		owner string,
		offset int,
		limit int,
	) (
		scope Scope,
		err error,
	)
	Outline(
		space string,
		owner string,
		path string,
	) (
		file FileOutline,
		found bool,
		err error,
	)
}
