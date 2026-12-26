package render

type Tokens interface {
	MintRunner(
		runnerID string,
	) string
	MintRelay(
		relayID string,
		runnerID string,
	) string
}
