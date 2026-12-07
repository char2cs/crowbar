package model

import "github.com/char2cs/crowbar/api/internal/domain"

type ThreadInfo struct {
	ID          domain.ThreadID
	SpaceID     string
	FolderID    string
	Title       string
	Provider    string
	State       ThreadState
	LastTurn    *TurnInfo
	PendingMove FolderKey
	MoveFailed  string
}
