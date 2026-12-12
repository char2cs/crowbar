package structure

import (
	"context"
	"fmt"
)

func (d *Delete) Thread(
	ctx context.Context,
	id string,
) (
	deleted []string,
	err error,
) {
	if deleted, err = d.threads.Delete(ctx, id); err != nil {
		return nil, fmt.Errorf("structure: delete thread %s: %w", id, err)
	}
	return deleted, nil
}
