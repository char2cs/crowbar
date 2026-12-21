package legacy

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	storerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/row"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

const migratedState = "suspended"

type Terminals struct {
	Sessions storerow.Writer[sessionrow.Row]
}

func (m Terminals) Open(
	context.Context,
	home.Home,
) (
	migration.TerminalWriter,
	error,
) {
	return m, nil
}

func (m Terminals) PutSession(
	ctx context.Context,
	record migration.TerminalRecord,
) error {
	err := m.Sessions.Save(ctx, sessionrow.Row{
		ID:           record.ID,
		ThreadID:     record.ThreadID,
		SpaceID:      record.SpaceID,
		CWD:          record.CWD,
		Shell:        record.Shell,
		ProfileID:    record.ProfileID,
		State:        migratedState,
		CreatedAt:    record.CreatedAt,
		LastActiveAt: record.LastActiveAt,
	})
	if err != nil {
		return fmt.Errorf("save session %s: %w", record.ID, err)
	}
	return nil
}

func (Terminals) Close() error {
	return nil
}
