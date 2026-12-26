package supplier

type Injections interface {
	Record(
		runnerID string,
		documents ...string,
	)
	Forget(
		runnerID string,
	)
}
