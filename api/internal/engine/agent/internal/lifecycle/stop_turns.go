package lifecycle

type StopTurns interface {
	LiveDiff(
		threadID string,
		runnerID string,
	) string
}
