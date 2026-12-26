package holdback

type Releasing interface {
	ReleaseRunner(
		chatID string,
		runnerID string,
	) []Frame
	Release(
		chatID string,
	) []Frame
}
