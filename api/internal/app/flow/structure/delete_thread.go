package structure

import (
	"context"
	"fmt"
)

func (d *Delete) Thread(
	ctx context.Context,
	id string,
) error {
	if err := d.threads.Delete(ctx, id); err != nil {
		return fmt.Errorf("structure: delete thread %s: %w", id, err)
	}
	return nil
}
