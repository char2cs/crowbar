package migration

import "time"

type legacyTerminalSession struct {
	SessionID    string    `gorm:"primaryKey" json:"sessionId"`
	ChatID       string    `gorm:"index"      json:"chatId"`
	ProjectID    string    `json:"projectId"`
	RepositoryID string    `gorm:"column:repo_id" json:"repoId"`
	CWD          string    `json:"cwd"`
	Shell        string    `json:"shell"`
	ProfileID    string    `json:"profileId"`
	State        string    `json:"state"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
}

func (legacyTerminalSession) TableName() string {
	return "terminal_sessions"
}
