package settings

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (o *Setter) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) error {
	if !record.KnownSurface(surface) {
		return fmt.Errorf("thread: set surface %s: %q: %w", id, surface, fault.ErrUnknownSurface)
	}
	if _, err := o.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	if _, err := o.deps.Records.Apply(ctx, edit.SetSurface{ThreadID: id, Surface: surface}); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	return nil
}
