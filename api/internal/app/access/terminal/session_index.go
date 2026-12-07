package terminal

type SessionIndex interface {
	ListSessionsForThread(
		threadID string,
	) []string
	ListSessionsForSpace(
		spaceID string,
	) []string
	StateOf(
		sessionID string,
	) (
		state string,
		ok bool,
	)
}
