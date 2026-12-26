package session

import "time"

type Row struct {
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

func (Row) TableName() string {
	return "terminal_sessions"
}
