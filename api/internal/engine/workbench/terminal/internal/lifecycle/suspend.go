package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const forcedNotice = "\r\n[crowbar] session suspended to free resources; re-open to restore\r\n"

func (l *Lifecycle) Suspend(
	ctx context.Context,
	sessionID string,
) {
	ent, ok := l.reg.Lookup(sessionID)
	if !ok {
		return
	}
	l.SuspendEntry(ctx, ent, Idle)
}

func (l *Lifecycle) SuspendEntry(
	ctx context.Context,
	ent *entry.Entry,
	mode Mode,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	l.suspendLocked(ctx, ent, mode)
}

func (l *Lifecycle) suspendLocked(
	ctx context.Context,
	ent *entry.Entry,
	mode Mode,
) {
	if ent.State != entry.Live || ent.Command {
		return
	}
	s := ent.Live()
	if !suspendable(s, mode) {
		return
	}
	blob := suspendBlob(s, mode)
	if err := l.store.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: suspend: keeping session live, screen not persisted", "session", ent.ID, "err", err)
		return
	}
	l.Park(ctx, ent, s, blob)
}

func suspendable(
	s *session.Session,
	mode Mode,
) bool {
	if mode == Forced {
		return s.ForceSuspendable()
	}
	return s.IdleSuspendable()
}

func suspendBlob(
	s *session.Session,
	mode Mode,
) []byte {
	if mode == Forced && !s.IsIdle() {
		return s.ForceSuspendSnapshot([]byte(forcedNotice))
	}
	blob, _ := s.Snapshot()
	return blob
}

func (l *Lifecycle) Park(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
	blob []byte,
) {
	ent.CWD = s.CWD()
	ent.LastActive = l.clock()
	l.store.SaveMeta(ctx, ent, persist.RowSuspended)
	ent.State = entry.Suspended
	ent.Sess.Store(nil)
	ent.Blob = blob
	s.Kill()
}
