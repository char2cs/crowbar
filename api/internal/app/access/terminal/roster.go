package terminal

type Roster interface {
	ForThread(
		threadID string,
	) []Session
	ForSpace(
		spaceID string,
	) []Session
}
