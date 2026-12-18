package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

const migratedSessionState = "suspended"

type migrateTerminals struct {
	sessions terminal.StoreWriter[terminal.StoreSession]
}

func (m migrateTerminals) Open(
	context.Context,
	home.Home,
) (
	migration.TerminalWriter,
	error,
) {
	return m, nil
}

func (m migrateTerminals) PutSession(
	ctx context.Context,
	record migration.TerminalRecord,
) error {
	err := m.sessions.Save(ctx, terminal.StoreSession{
		ID:           record.ID,
		ThreadID:     record.ThreadID,
		SpaceID:      record.SpaceID,
		CWD:          record.CWD,
		Shell:        record.Shell,
		ProfileID:    record.ProfileID,
		State:        migratedSessionState,
		CreatedAt:    record.CreatedAt,
		LastActiveAt: record.LastActiveAt,
	})
	if err != nil {
		return fmt.Errorf("save session %s: %w", record.ID, err)
	}
	return nil
}

func (migrateTerminals) Close() error {
	return nil
}
