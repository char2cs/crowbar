package thread

type Thread struct {
	ID          string
	SpaceID     string
	FolderID    *string
	Title       string
	Provider    string
	State       State
	LastTurn    *Turn
	PendingMove *string
	MoveFailed  *string
}
