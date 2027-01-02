package credential

type Minter interface {
	MintRunnerToken(
		runnerID string,
	) (
		string,
		error,
	)
}
