package presence

type Surfaces interface {
	Set(
		runnerID string,
		surface string,
	)
	Get(
		runnerID string,
	) string
	Drop(
		runnerID string,
	)
}
