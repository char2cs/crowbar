package roster

type Roster interface {
	ForThread(
		threadID string,
	) []Session
	ForSpace(
		spaceID string,
	) []Session
	ForRow(
		folderID string,
	) []Session
}
