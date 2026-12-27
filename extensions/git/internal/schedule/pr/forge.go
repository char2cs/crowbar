package pr

type Forge interface {
	PollOnView(
		cwd string,
		branch string,
	) (
		answer Answer,
		err error,
	)
	Survey(cwd string) (
		survey Survey,
		err error,
	)
}
