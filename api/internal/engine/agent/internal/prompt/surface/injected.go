package surface

type Injected interface {
	RecordInjection(
		runnerID string,
		docs ...string,
	)
}
