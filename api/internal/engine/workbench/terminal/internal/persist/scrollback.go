package persist

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
)

func (p *Persister) DeleteRow(
	ctx context.Context,
	sessionID string,
) {
	if err := p.store.Delete(ctx, sessionID); err != nil {
		slog.WarnContext(ctx, "terminal: restore: delete row", "session", sessionID, "err", err)
	}
}

func (p *Persister) DeleteScrollback(
	owner entry.Owner,
	sessionID string,
) {
	if err := p.Buffer(owner).Delete(sessionID); err != nil {
		slog.Warn("terminal: restore: remove scrollback", "session", sessionID, "err", err)
	}
}

func (p *Persister) ReadScrollback(
	owner entry.Owner,
	sessionID string,
) []byte {
	data, err := p.Buffer(owner).Read(sessionID)
	if err != nil {
		slog.Warn("terminal: restore: read scrollback", "session", sessionID, "err", err)
		return nil
	}
	return data
}
