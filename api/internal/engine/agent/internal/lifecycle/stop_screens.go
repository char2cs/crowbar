package lifecycle

type StopScreens interface {
	BracketedPaste(
		sessionID string,
	) (
		bool,
		error,
	)
}
