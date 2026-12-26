package injection

type Registry interface {
	RecordInjection(
		runnerID string,
		docs ...string,
	)
	ConsumeInjectedPrefix(
		runnerID string,
		text string,
	) (
		remainder string,
		found bool,
	)
	ForgetRunner(
		runnerID string,
	)
}
