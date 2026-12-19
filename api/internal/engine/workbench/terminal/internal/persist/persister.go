package persist

import (
	"context"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persistence"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
)

const (
	RowDetached  = "detached"
	RowSuspended = "suspended"
)

type Persister struct {
	store Store
	home  string
	clock func() time.Time
}

func New(
	store Store,
	home string,
	clock func() time.Time,
) *Persister {
	return &Persister{store: store, home: home, clock: clock}
}

func (p *Persister) Buffer(
	owner entry.Owner,
) *persistence.Buffer {
	if owner.ThreadID != "" {
		return persistence.New(paths.TerminalDir(p.home, owner.ThreadID))
	}
	return persistence.New(paths.SpaceTerminalsDir(p.home, owner.SpaceID))
}

func (p *Persister) SaveMeta(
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

func (p *Persister) WriteBuf(
	ent *entry.Entry,
	blob []byte,
) error {
	return p.Buffer(ent.Owner).Write(ent.ID, blob)
}

func (p *Persister) Discard(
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

func (p *Persister) List(
	ctx context.Context,
) (
	[]sessionrow.Row,
	error,
) {
	return p.store.List(ctx)
}
