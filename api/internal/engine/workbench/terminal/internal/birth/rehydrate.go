package birth

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	sessionrow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/session"
)

type outcome uint8

const (
	outcomeRestored outcome = iota + 1
	outcomeDropped
	outcomeEvicted
)

func (b *Birth) RestorePersisted(
	ctx context.Context,
) error {
	rows, err := b.store.List(ctx)
	if err != nil {
		return fmt.Errorf("terminal: restore: list: %w", err)
	}
	slices.SortStableFunc(rows, newestFirst)
	counts := make(map[outcome]int)
	for _, row := range rows {
		counts[b.restoreRow(ctx, row)]++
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

func (b *Birth) restoreRow(
	ctx context.Context,
	row sessionrow.Row,
) outcome {
	owner := entry.Owner{SpaceID: row.SpaceID, ThreadID: row.ThreadID, FolderID: row.FolderID}
	if owner.Key() == "" {
		b.store.DeleteRow(ctx, row.ID)
		return outcomeDropped
	}
	if len(b.reg.IDs()) >= b.maxSessions {
		b.store.DeleteRow(ctx, row.ID)
		b.store.DeleteScrollback(owner, row.ID)
		return outcomeEvicted
	}
	b.reg.Register(&entry.Entry{
		ID:         row.ID,
		Owner:      owner,
		State:      entry.Suspended,
		Shell:      row.Shell,
		CWD:        row.CWD,
		ProfileID:  row.ProfileID,
		Blob:       b.store.ReadScrollback(owner, row.ID),
		LastActive: row.LastActiveAt,
	})
	return outcomeRestored
}

func newestFirst(
	a sessionrow.Row,
	b sessionrow.Row,
) int {
	return b.LastActiveAt.Compare(a.LastActiveAt)
}
