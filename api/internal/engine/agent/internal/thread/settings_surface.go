package thread

import (
	"context"
	"fmt"
)

func (t *Thread) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) error {
	if !KnownSurface(surface) {
		return fmt.Errorf("thread: set surface %s: %q: %w", id, surface, ErrUnknownSurface)
	}
	if _, err := t.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	if _, err := t.deps.Records.Apply(ctx, RecordSetSurface{ThreadID: id, Surface: surface}); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	return nil
}
