package haltdep

type StopTurns interface {
	LiveDiff(
		threadID string,
		runnerID string,
	) string
}
