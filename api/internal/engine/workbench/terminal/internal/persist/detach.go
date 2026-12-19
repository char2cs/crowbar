package persist

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

func (p *Persister) OnDetach(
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

func (p *Persister) Flush(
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
