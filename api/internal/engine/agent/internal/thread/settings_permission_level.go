package thread

import (
	"context"
	"fmt"
	"slices"
)

func (t *Thread) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	levels, err := t.deps.Permissions.Levels(ctx, record.ProviderID)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: levels: %w", id, err)
	}
	if !slices.Contains(levels, level) {
		return fmt.Errorf("thread: set permission level %s: %q: %w", id, level, ErrUnknownLevel)
	}
	if _, err := t.deps.Records.Apply(ctx, RecordSetPermissionLevel{ThreadID: id, Level: level, Explicit: true}); err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	return nil
}
