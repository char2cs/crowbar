package haltdep

type StopScreens interface {
	BracketedPaste(
		sessionID string,
	) (
		bool,
		error,
	)
}
