package paste

type StopBracketedPaste interface {
	BracketedPaste(
		sessionID string,
	) (
		bool,
		error,
	)
}
