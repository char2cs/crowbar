package prompt

type Injected interface {
	RecordInjection(
		runnerID string,
		docs ...string,
	)
}
