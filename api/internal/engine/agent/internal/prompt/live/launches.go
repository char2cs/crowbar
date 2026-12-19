package live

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
