package port

type RunnerSurface interface {
	ShowingNativeView(
		runnerID string,
	) bool
}
