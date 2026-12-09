package lifecycle

type RunnerAnswerReleaser interface {
	ReleaseRunner(
		runnerID string,
	)
}
