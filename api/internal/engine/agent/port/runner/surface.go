package runner

type Surface interface {
	ShowingNativeView(
		runnerID string,
	) bool
}
