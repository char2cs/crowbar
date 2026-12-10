package terminal

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persistence"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	rowDetached  = "detached"
	rowSuspended = "suspended"
)

func (e *Engine) buffer(
	owner Owner,
) *persistence.Buffer {
	if owner.ThreadID != "" {
		return persistence.New(paths.TerminalDir(e.home, owner.ThreadID))
	}
	return persistence.New(paths.SpaceTerminalsDir(e.home, owner.SpaceID))
}

func (e *Engine) saveMeta(
	ctx context.Context,
	ent *sessionEntry,
	state string,
) {
	cwd := ent.cwd
	if s := ent.sess.Load(); s != nil {
		cwd = s.CWD()
	}
	err := e.sessions.Save(ctx, StoreSession{
		ID:           ent.id,
		ThreadID:     ent.owner.ThreadID,
		SpaceID:      ent.owner.SpaceID,
		FolderID:     ent.owner.FolderID,
		CWD:          cwd,
		Shell:        ent.shell,
		ProfileID:    ent.profileID,
		State:        state,
		LastActiveAt: ent.lastActive,
	})
	if err != nil {
		slog.Warn("terminal: save session meta", "session", ent.id, "state", state, "err", err)
	}
}

func (e *Engine) writeBuf(
	ent *sessionEntry,
	blob []byte,
) error {
	return e.buffer(ent.owner).Write(ent.id, blob)
}

func (e *Engine) discardPersisted(
	ctx context.Context,
	ent *sessionEntry,
) {
	if err := e.buffer(ent.owner).Delete(ent.id); err != nil {
		slog.Warn("terminal: delete scrollback", "session", ent.id, "err", err)
	}
	if err := e.sessions.Delete(ctx, ent.id); err != nil {
		slog.Warn("terminal: delete session meta", "session", ent.id, "err", err)
	}
}

func (e *Engine) persistOnDetach(
	ctx context.Context,
	ent *sessionEntry,
	s *session.Session,
) {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	superseded := ent.state != stateLive || ent.sess.Load() != s
	inUse := ent.command || s.AttachedCount() > 0
	if superseded || inUse {
		return
	}
	ent.lastActive = e.clock()
	blob, _ := s.Snapshot()
	if err := e.writeBuf(ent, blob); err != nil {
		slog.Warn("terminal: detach: persist scrollback", "session", ent.id, "err", err)
	}
	e.saveMeta(ctx, ent, rowDetached)
}

func (e *Engine) flushOnce(
	ctx context.Context,
	ent *sessionEntry,
) {
	ent.mu.Lock()
	defer ent.mu.Unlock()
	if ent.state != stateLive || ent.command {
		return
	}
	blob, changed := ent.sess.Load().Snapshot()
	if !changed {
		return
	}
	if err := e.writeBuf(ent, blob); err != nil {
		slog.Warn("terminal: maintenance: flush scrollback", "session", ent.id, "err", err)
		return
	}
	e.saveMeta(ctx, ent, ent.stateStringLocked())
}
