package persist

import (
	"context"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/entry"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/session"
)

const (
	RowDetached  = "detached"
	RowSuspended = "suspended"
)

type Archive struct {
	store Store
	home  string
	clock func() time.Time
}

func New(
	store Store,
	home string,
	clock func() time.Time,
) *Archive {
	return &Archive{store: store, home: home, clock: clock}
}

func (a *Archive) Buffer(
	owner domainterminal.Owner,
) *Buffer {
	if owner.ThreadID != "" {
		return NewBuffer(paths.TerminalDir(a.home, owner.ThreadID))
	}
	return NewBuffer(paths.SpaceTerminalsDir(a.home, owner.SpaceID))
}

func (a *Archive) SaveCreated(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.LastActive = a.clock()
	a.SaveMeta(ctx, ent, RowDetached)
}

func (a *Archive) SaveMeta(
	ctx context.Context,
	ent *entry.Entry,
	state string,
) {
	cwd := ent.CWD
	if s := ent.Live(); s != nil {
		cwd = s.CWD()
	}
	err := a.store.Save(ctx, sessionrow.Row{
		ID:           ent.ID,
		ThreadID:     ent.Owner.ThreadID,
		SpaceID:      ent.Owner.SpaceID,
		FolderID:     ent.Owner.FolderID,
		CWD:          cwd,
		Shell:        ent.Shell,
		ProfileID:    ent.ProfileID,
		State:        state,
		LastActiveAt: ent.LastActive,
	})
	if err != nil {
		slog.Warn("terminal: save session meta", "session", ent.ID, "state", state, "err", err)
	}
}

func (a *Archive) WriteBuf(
	ent *entry.Entry,
	blob []byte,
) error {
	return a.Buffer(ent.Owner).Write(ent.ID, blob)
}

func (a *Archive) Discard(
	ctx context.Context,
	ent *entry.Entry,
) {
	if err := a.Buffer(ent.Owner).Delete(ent.ID); err != nil {
		slog.Warn("terminal: delete scrollback", "session", ent.ID, "err", err)
	}
	if err := a.store.Delete(ctx, ent.ID); err != nil {
		slog.Warn("terminal: delete session meta", "session", ent.ID, "err", err)
	}
}

func (a *Archive) List(
	ctx context.Context,
) (
	[]sessionrow.Row,
	error,
) {
	return a.store.List(ctx)
}

func (a *Archive) OnDetach(
	ctx context.Context,
	ent *entry.Entry,
	s *session.Session,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	superseded := ent.State != entry.Live || ent.Live() != s
	inUse := ent.Command || s.AttachedCount() > 0
	if superseded || inUse {
		return
	}
	ent.LastActive = a.clock()
	blob, _ := s.Snapshot()
	if err := a.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: detach: persist scrollback", "session", ent.ID, "err", err)
	}
	a.SaveMeta(ctx, ent, RowDetached)
}

func (a *Archive) Flush(
	ctx context.Context,
	ent *entry.Entry,
) {
	ent.Mu.Lock()
	defer ent.Mu.Unlock()
	if ent.State != entry.Live || ent.Command {
		return
	}
	blob, changed := ent.Live().Snapshot()
	if !changed {
		return
	}
	if err := a.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: maintenance: flush scrollback", "session", ent.ID, "err", err)
		return
	}
	a.SaveMeta(ctx, ent, ent.StateNameLocked())
}

func (a *Archive) DeleteRow(
	ctx context.Context,
	sessionID string,
) {
	if err := a.store.Delete(ctx, sessionID); err != nil {
		slog.WarnContext(ctx, "terminal: restore: delete row", "session", sessionID, "err", err)
	}
}

func (a *Archive) DeleteScrollback(
	owner domainterminal.Owner,
	sessionID string,
) {
	if err := a.Buffer(owner).Delete(sessionID); err != nil {
		slog.Warn("terminal: restore: remove scrollback", "session", sessionID, "err", err)
	}
}

func (a *Archive) ReadScrollback(
	owner domainterminal.Owner,
	sessionID string,
) []byte {
	data, err := a.Buffer(owner).Read(sessionID)
	if err != nil {
		slog.Warn("terminal: restore: read scrollback", "session", sessionID, "err", err)
		return nil
	}
	return data
}
