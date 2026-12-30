package rowwork

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/work"
)

func Announce(
	ctx context.Context,
	changed <-chan work.Row,
	events Journal,
	identifiers Identifiers,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case row := <-changed:
			announce(ctx, row, events, identifiers)
		}
	}
}

func announce(
	ctx context.Context,
	row work.Row,
	events Journal,
	identifiers Identifiers,
) {
	fact := event.Fact{ID: identifiers.New(), Name: event.FolderChanged, Space: row.Space, Target: row.Folder}
	if err := events.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "rowwork: announce", "space", row.Space, "folder", row.Folder, "err", err)
	}
}
