package terminal

import (
	"context"
	"log/slog"
)

func (e *Engine) Shutdown(
	ctx context.Context,
) {
	e.stopOnce.Do(func() { close(e.stop) })
	<-e.maintDone
	e.releaseTicks()
	reaped := e.reaps.drain()
	ctx = context.WithoutCancel(ctx)
	for _, ent := range e.snapshot() {
		ent.mu.Lock()
		effects := e.shutdownLocked(ctx, ent)
		e.unregister(ent)
		ent.mu.Unlock()
		runEffects(effects)
	}
	<-reaped
}

func (e *Engine) shutdownLocked(
	ctx context.Context,
	ent *sessionEntry,
) []func() {
	if ent.state != stateLive {
		return nil
	}
	s := ent.sess.Load()
	if ent.command {
		s.Kill()
		return e.endLocked(ctx, ent, stateExited, s.ExitCode())
	}
	blob, _ := s.Snapshot()
	if err := e.writeBuf(ent, blob); err != nil {
		slog.Warn("terminal: shutdown: screen not persisted", "session", ent.id, "err", err)
	}
	e.parkLocked(ctx, ent, s, blob)
	return nil
}
