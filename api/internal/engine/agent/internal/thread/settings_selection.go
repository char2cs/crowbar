package thread

import (
	"context"
	"fmt"
)

func (t *Thread) SetSelection(
	ctx context.Context,
	id string,
	model string,
	effort string,
) error {
	if _, err := t.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	if _, err := t.deps.Records.Apply(ctx, RecordSetSelection{ThreadID: id, Model: model, Effort: effort}); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	return nil
}
