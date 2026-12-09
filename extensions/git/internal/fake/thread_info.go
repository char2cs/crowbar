package fake

type ThreadInfo struct {
	ID          string
	SpaceID     string
	FolderID    *string
	Title       string
	Provider    string
	State       string
	LastTurn    *TurnInfo
	PendingMove *string
	MoveFailed  *string
}
