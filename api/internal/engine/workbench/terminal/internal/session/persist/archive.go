package persist

import (
	"context"
	"log/slog"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/core/paths"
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

func (p *Archive) Buffer(
	owner domainterminal.Owner,
) *Buffer {
	if owner.ThreadID != "" {
		return NewBuffer(paths.TerminalDir(p.home, owner.ThreadID))
	}
	return NewBuffer(paths.SpaceTerminalsDir(p.home, owner.SpaceID))
}

func (p *Archive) SaveMeta(
	ctx context.Context,
	ent *entry.Entry,
	state string,
) {
	cwd := ent.CWD
	if s := ent.Live(); s != nil {
		cwd = s.CWD()
	}
	err := p.store.Save(ctx, sessionrow.Row{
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

func (p *Archive) WriteBuf(
	ent *entry.Entry,
	blob []byte,
) error {
	return p.Buffer(ent.Owner).Write(ent.ID, blob)
}

func (p *Archive) Discard(
	ctx context.Context,
	ent *entry.Entry,
) {
	if err := p.Buffer(ent.Owner).Delete(ent.ID); err != nil {
		slog.Warn("terminal: delete scrollback", "session", ent.ID, "err", err)
	}
	if err := p.store.Delete(ctx, ent.ID); err != nil {
		slog.Warn("terminal: delete session meta", "session", ent.ID, "err", err)
	}
}

func (p *Archive) List(
	ctx context.Context,
) (
	[]sessionrow.Row,
	error,
) {
	return p.store.List(ctx)
}

func (p *Archive) OnDetach(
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
	ent.LastActive = p.clock()
	blob, _ := s.Snapshot()
	if err := p.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: detach: persist scrollback", "session", ent.ID, "err", err)
	}
	p.SaveMeta(ctx, ent, RowDetached)
}

func (p *Archive) Flush(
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
	if err := p.WriteBuf(ent, blob); err != nil {
		slog.Warn("terminal: maintenance: flush scrollback", "session", ent.ID, "err", err)
		return
	}
	p.SaveMeta(ctx, ent, ent.StateNameLocked())
}

func (p *Archive) DeleteRow(
	ctx context.Context,
	sessionID string,
) {
	if err := p.store.Delete(ctx, sessionID); err != nil {
		slog.WarnContext(ctx, "terminal: restore: delete row", "session", sessionID, "err", err)
	}
}

func (p *Archive) DeleteScrollback(
	owner domainterminal.Owner,
	sessionID string,
) {
	if err := p.Buffer(owner).Delete(sessionID); err != nil {
		slog.Warn("terminal: restore: remove scrollback", "session", sessionID, "err", err)
	}
}

func (p *Archive) ReadScrollback(
	owner domainterminal.Owner,
	sessionID string,
) []byte {
	data, err := p.Buffer(owner).Read(sessionID)
	if err != nil {
		slog.Warn("terminal: restore: read scrollback", "session", sessionID, "err", err)
		return nil
	}
	return data
}
