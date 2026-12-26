package exit

type Starts interface {
	MarkStarted(
		runnerID string,
	) (
		exitedEarly bool,
	)
	ExitBeforeStart(
		runnerID string,
	) bool
	InTurnOrder(
		threadID string,
		run func(),
	)
}
