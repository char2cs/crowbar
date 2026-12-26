package paste

type Bracketed interface {
	BracketedPaste(
		sessionID string,
	) (
		bool,
		error,
	)
}
