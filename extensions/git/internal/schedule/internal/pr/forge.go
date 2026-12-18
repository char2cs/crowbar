package pr

type Forge interface {
	PollOnView(
		cwd string,
		branch string,
	) (
		pull *PullRequest,
		err error,
	)
}
