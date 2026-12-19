package runner

type AnswerReleaser interface {
	ReleaseRunner(
		runnerID string,
	)
}
