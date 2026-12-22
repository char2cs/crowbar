package legacy

import (
	"context"
	"fmt"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

const migratedState = "suspended"

type Terminals struct {
	Sessions terminal.StoreWriter[terminal.StoreSession]
}

func (m Terminals) Open(
	context.Context,
	home.Home,
) (
	terminalWriter,
	error,
) {
	return m, nil
}

func (m Terminals) PutSession(
	ctx context.Context,
	record domainterminal.Record,
) error {
	err := m.Sessions.Save(ctx, terminal.StoreSession{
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
