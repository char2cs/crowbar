package prompt

type Launches interface {
	BeginLaunch(
		runnerID string,
	) (
		end func(),
	)
	Launching(
		runnerID string,
	) bool
}
