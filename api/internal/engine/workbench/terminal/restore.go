package terminal

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
)

func (e *Engine) RestorePersisted(
	ctx context.Context,
) error {
	rows, err := e.sessions.List(ctx)
	if err != nil {
		return fmt.Errorf("terminal: restore: list: %w", err)
	}
	slices.SortStableFunc(rows, newestFirst)
	counts := make(map[restoreOutcome]int)
	for _, row := range rows {
		counts[e.restoreRow(ctx, row)]++
	}
	if len(rows) > 0 {
		slog.InfoContext(ctx, "terminal: restored persisted sessions",
			"restored", counts[outcomeRestored],
			"dropped_orphans", counts[outcomeDropped],
			"evicted_over_cap", counts[outcomeEvicted],
		)
	}
	return nil
}

func (e *Engine) restoreRow(
	ctx context.Context,
	row StoreSession,
) restoreOutcome {
	owner := Owner{SpaceID: row.SpaceID, ThreadID: row.ThreadID, FolderID: row.FolderID}
	if ownerKey(owner) == "" {
		e.deleteRow(ctx, row.ID)
		return outcomeDropped
	}
	if len(e.ListSessions()) >= e.limits.MaxSessions {
		e.deleteRow(ctx, row.ID)
		e.deleteScrollback(owner, row.ID)
		return outcomeEvicted
	}
	e.register(&sessionEntry{
		id:         row.ID,
		owner:      owner,
		state:      stateSuspended,
		shell:      row.Shell,
		cwd:        row.CWD,
		profileID:  row.ProfileID,
		blob:       e.readScrollback(owner, row.ID),
		lastActive: row.LastActiveAt,
	})
	return outcomeRestored
}

func (e *Engine) deleteRow(
	ctx context.Context,
	sessionID string,
) {
	if err := e.sessions.Delete(ctx, sessionID); err != nil {
		slog.WarnContext(ctx, "terminal: restore: delete row", "session", sessionID, "err", err)
	}
}

func (e *Engine) deleteScrollback(
	owner Owner,
	sessionID string,
) {
	if err := e.buffer(owner).Delete(sessionID); err != nil {
		slog.Warn("terminal: restore: remove scrollback", "session", sessionID, "err", err)
	}
}

func (e *Engine) readScrollback(
	owner Owner,
	sessionID string,
) []byte {
	data, err := e.buffer(owner).Read(sessionID)
	if err != nil {
		slog.Warn("terminal: restore: read scrollback", "session", sessionID, "err", err)
		return nil
	}
	return data
}

func newestFirst(
	a StoreSession,
	b StoreSession,
) int {
	return b.LastActiveAt.Compare(a.LastActiveAt)
}
