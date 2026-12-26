package prompt

type Prefixes interface {
	ConsumeInjectedPrefix(
		runnerID string,
		text string,
	) (
		remainder string,
		found bool,
	)
}
