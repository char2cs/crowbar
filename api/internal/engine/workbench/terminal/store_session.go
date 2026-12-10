package terminal

import "time"

type StoreSession struct {
	ID           string    `json:"sessionId"`
	ThreadID     string    `json:"threadId"`
	SpaceID      string    `json:"spaceId"`
	FolderID     string    `json:"folderId,omitempty"`
	CWD          string    `json:"cwd"`
	Shell        string    `json:"shell"`
	ProfileID    string    `json:"profileId"`
	State        string    `json:"state"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
}

func (StoreSession) TableName() string {
	return "terminal_sessions"
}
