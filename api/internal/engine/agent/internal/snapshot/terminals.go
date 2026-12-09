package snapshot

type Terminals interface {
	TerminalSession(
		runnerID string,
	) (
		string,
		bool,
	)
}
