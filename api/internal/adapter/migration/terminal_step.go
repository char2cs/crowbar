package migration

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const terminalScope = "terminal-sessions"

type terminalStep struct {
	destination TerminalDestination
}

func TerminalImpl(
	destination TerminalDestination,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: terminalStep{destination: destination}.apply}
}

func (s terminalStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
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
	writer TerminalWriter,
	cp *migrate.Checkpoints,
	session legacyTerminalSession,
) error {
	key := terminalScope + "#" + session.SessionID
	if cp.Done(key) {
		return nil
	}
	if err := writer.PutSession(ctx, session.record()); err != nil {
		return fmt.Errorf("migration: %s: write %s: %w", terminalScope, key, err)
	}
	if err := cp.Mark(key, migrate.Counts{terminalSessionsImported: 1}); err != nil {
		return fmt.Errorf("migration: %s: checkpoint %s: %w", terminalScope, key, err)
	}
	return nil
}
