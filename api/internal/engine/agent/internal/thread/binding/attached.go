package binding

type Attached[A any] interface {
	Set(
		runnerID string,
		view AttachedView[A],
	)
	Get(
		runnerID string,
	) (
		view AttachedView[A],
		ok bool,
	)
	Drop(
		runnerID string,
	)
}
