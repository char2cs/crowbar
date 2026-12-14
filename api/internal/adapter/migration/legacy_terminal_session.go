package migration

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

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

func (s legacyTerminalSession) record() (
	record TerminalRecord,
) {
	return TerminalRecord{
		ID:           s.SessionID,
		ThreadID:     s.ChatID,
		SpaceID:      s.ProjectID,
		CWD:          s.CWD,
		Shell:        s.Shell,
		ProfileID:    s.ProfileID,
		CreatedAt:    s.CreatedAt,
		LastActiveAt: s.LastActiveAt,
	}
}

const (
	terminalSessionsTable    = "terminal_sessions"
	terminalSessionsImported = "terminal_sessions_imported"
)

func readLegacyTerminalSessions(
	ctx context.Context,
	h home.Home,
) (
	sessions []legacyTerminalSession,
	err error,
) {
	db, err := openExistingDB(viewDBPath(h))
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, closeExistingDB(db)) }()
	present, err := hasTable(ctx, db, terminalSessionsTable)
	if err != nil || !present {
		return nil, err
	}
	if err = db.WithContext(ctx).Table(terminalSessionsTable).Order("session_id").Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("migration: read terminal sessions: %w", err)
	}
	return sessions, nil
}
