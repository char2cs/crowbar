package terminal

import (
	"context"
	"errors"
	"fmt"

	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const terminalScope = "terminal-sessions"

type terminalStep struct {
	destination Destination
}

func Impl(
	destination Destination,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: terminalStep{destination: destination}.apply}
}

func (s terminalStep) apply(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	sessions, err := readLegacyTerminalSessions(ctx, env.Home)
	if err != nil || len(sessions) == 0 {
		return nil, err
	}
	writer, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: %s: open destination: %w", terminalScope, err)
	}
	defer func() { err = errors.Join(err, writer.Close()) }()
	for _, session := range sessions {
		if err := putTerminalSession(ctx, writer, cp, session); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func putTerminalSession(
	ctx context.Context,
	writer Writer,
	cp *savepoint.Checkpoints,
	session Session,
) error {
	key := terminalScope + "#" + session.SessionID
	if cp.Done(key) {
		return nil
	}
	if err := writer.PutSession(ctx, session.record()); err != nil {
		return fmt.Errorf("migration: %s: write %s: %w", terminalScope, key, err)
	}
	if err := cp.Mark(key, tally.Counts{terminalSessionsImported: 1}); err != nil {
		return fmt.Errorf("migration: %s: checkpoint %s: %w", terminalScope, key, err)
	}
	return nil
}
