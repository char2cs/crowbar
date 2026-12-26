package exit

type Marks interface {
	MarkExiting(
		runnerID string,
		cause string,
	) (
		exited <-chan struct{},
		ok bool,
	)
	NoteCause(
		runnerID string,
		cause string,
	)
	KeepLive(
		runnerID string,
	)
}
