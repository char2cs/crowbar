package runstate

type Terminals interface {
	TerminalSession(
		runnerID string,
	) (
		string,
		bool,
	)
}
