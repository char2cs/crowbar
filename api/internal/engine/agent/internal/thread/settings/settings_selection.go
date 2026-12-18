package settings

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
)

func (o *Setter) SetSelection(
	ctx context.Context,
	id string,
	model string,
	effort string,
) error {
	if _, err := o.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	if _, err := o.deps.Records.Apply(ctx, edit.SetSelection{ThreadID: id, Model: model, Effort: effort}); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	return nil
}
