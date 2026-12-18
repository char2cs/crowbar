package settings

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func (o *Setter) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	levels, err := o.deps.Permissions.Levels(ctx, record.ProviderID)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: levels: %w", id, err)
	}
	if !slices.Contains(levels, level) {
		return fmt.Errorf("thread: set permission level %s: %q: %w", id, level, fault.ErrUnknownLevel)
	}
	if _, err := o.deps.Records.Apply(ctx, edit.SetPermissionLevel{ThreadID: id, Level: level, Explicit: true}); err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	return nil
}
