package pr

type Forge interface {
	PollOnView(
		cwd string,
		branch string,
	) (
		pull *PullRequest,
		protected bool,
		err error,
	)
}
