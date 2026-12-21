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
	) (
		string,
		error,
	)
}
