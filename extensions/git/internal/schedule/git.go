package schedule

type Git interface {
	Fetch(
		cwd string,
		branch string,
	) error
	FastForward(
		cwd string,
		ref string,
	) error
}
