package rowwork

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

func Announce(
	ctx context.Context,
	changed <-chan row.Ref,
	events Journal,
	identifiers Identifiers,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case changedRow := <-changed:
			announce(ctx, changedRow, events, identifiers)
		}
	}
}

func announce(
	ctx context.Context,
	changed row.Ref,
	events Journal,
	identifiers Identifiers,
) {
	fact := event.Fact{ID: identifiers.New(), Name: event.FolderChanged, Space: changed.Space, Target: changed.Folder}
	if err := events.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "rowwork: announce", "space", changed.Space, "folder", changed.Folder, "err", err)
	}
}
