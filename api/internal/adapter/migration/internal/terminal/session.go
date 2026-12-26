package terminal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type Session struct {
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

func (Session) TableName() string {
	return "terminal_sessions"
}

func (s Session) record() (
	record terminal.Record,
) {
	return terminal.Record{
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
	sessions []Session,
	err error,
) {
	db, err := sqlite.OpenExisting(location.ViewPath(h))
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, location.CloseExisting(db)) }()
	present, err := sqlite.HasTable(ctx, db, terminalSessionsTable)
	if err != nil || !present {
		return nil, err
	}
	if err = db.WithContext(ctx).Table(terminalSessionsTable).Order("session_id").Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("migration: read terminal sessions: %w", err)
	}
	return sessions, nil
}
