package credential

type Minter interface {
	MintRunnerToken(
		runnerID string,
	) (
		string,
		error,
	)
	MintRelayToken(
		relayID string,
		runnerID string,
	) (
		string,
		error,
	)
}
