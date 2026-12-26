package conn

type ApiserveWatch interface {
	Exit(
		runnerID string,
		onExit func(lost string),
	) bool
}
