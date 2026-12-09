package lifecycle

type SpawnTokens interface {
	MintRunner(
		runnerID string,
	) string
	MintRelay(
		relayID string,
	) string
}
