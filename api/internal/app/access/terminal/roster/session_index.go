package roster

type SessionIndex interface {
	ListSessionsOf(
		owner string,
	) []string
	StateOf(
		sessionID string,
	) (
		state string,
		ok bool,
	)
}
