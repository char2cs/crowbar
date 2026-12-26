package decoration

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
)

type service struct {
	source Source
}

func New(
	source Source,
) Access {
	return &service{source: source}
}

func (a *service) Snapshot(
	ctx context.Context,
	spaceID string,
) (
	view decorationview.SnapshotView,
	err error,
) {
	snapshot, err := a.source.Decorations(ctx, spaceID)
	if err != nil {
		return view, fmt.Errorf("decoration: snapshot %s: %w", spaceID, err)
	}
	view.Revision = snapshot.Revision
	view.Entries = make([]decorationview.EntryView, 0, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		view.Entries = append(view.Entries, decorationview.EntryView{
			Owner:      entry.Key.Owner.String(),
			Space:      entry.Key.Space,
			TargetKind: string(entry.Key.Target.Kind),
			TargetID:   entry.Key.Target.ID,
			Surface:    entry.Key.Surface,
			Items:      entry.Items,
		})
	}
	return view, nil
}
