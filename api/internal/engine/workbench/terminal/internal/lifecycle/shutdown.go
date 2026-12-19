package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
)

func (l *Lifecycle) Shutdown(
	ctx context.Context,
) {
	reaped := l.reaps.Drain()
	ctx = context.WithoutCancel(ctx)
	for _, ent := range l.reg.Snapshot() {
		ent.Mu.Lock()
		effects := l.shutdownLocked(ctx, ent)
		l.reg.Unregister(ent)
		ent.Mu.Unlock()
		Run(effects)
	}
	<-reaped
}

func (l *Lifecycle) shutdownLocked(
	ctx context.Context,
	ent *entry.Entry,
) []func() {
	if ent.State != entry.Live {
		return nil
	}
	s := ent.Live()
	if ent.Command {
		s.Kill()
		return l.End(ctx, ent, entry.Exited, s.ExitCode())
	}
	blob, _ := s.Snapshot()
	if err := l.store.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: shutdown: screen not persisted", "session", ent.ID, "err", err)
	}
	l.Park(ctx, ent, s, blob)
	return nil
}
