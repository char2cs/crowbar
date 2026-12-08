package port

type InjectedPrefixes interface {
	ConsumeInjectedPrefix(
		runnerID string,
		text string,
	) (
		remainder string,
		found bool,
	)
}
