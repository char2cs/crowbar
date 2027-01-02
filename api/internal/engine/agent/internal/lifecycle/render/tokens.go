package render

type Tokens interface {
	MintRunner(
		runnerID string,
	) string
}
