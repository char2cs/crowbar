package lifecycle

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
)

const terminateGrace = 3 * time.Second

func (l *Lifecycle) KillLocked(
	ctx context.Context,
	ent *entry.Entry,
) []func() {
	switch ent.State {
	case entry.Live:
		s := ent.Live()
		s.Kill()
		return l.End(ctx, ent, entry.Exited, s.ExitCode())
	case entry.Suspended:
		return l.End(ctx, ent, entry.Removed, NoExitCode)
	case entry.Exited, entry.Removed:
		return nil
	}
	return nil
}

func (l *Lifecycle) kill(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	effects := l.KillLocked(ctx, ent)
	ent.Mu.Unlock()
	Run(effects)
}

func (l *Lifecycle) Kill(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: kill: %w: %s", domain.ErrTerminalSessionNotFound, sessionID)
	}
	l.kill(ctx, ent)
	return nil
}

func (l *Lifecycle) TerminateGraceful(
	ctx context.Context,
	sessionID string,
) error {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return fmt.Errorf("terminal: terminate: %w: %s", domain.ErrTerminalSessionNotFound, sessionID)
	}
	if s := ent.Live(); s != nil {
		s.Terminate(terminateGrace)
	}
	l.kill(ctx, ent)
	return nil
}

func (l *Lifecycle) KillThread(
	ctx context.Context,
	threadID string,
) {
	for _, ent := range l.reg.ThreadEntries(threadID) {
		l.kill(ctx, ent)
	}
}

func (l *Lifecycle) Evict(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	var effects []func()
	if ent.State == entry.Suspended {
		effects = l.End(ctx, ent, entry.Removed, NoExitCode)
	}
	ent.Mu.Unlock()
	Run(effects)
}
