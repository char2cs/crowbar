package removal

import (
	"context"
	"fmt"
)

func (d *deletion) Thread(
	ctx context.Context,
	id string,
) (
	deleted []string,
	err error,
) {
	if deleted, err = d.remover.Delete(ctx, id); err != nil {
		return nil, fmt.Errorf("structure: delete thread %s: %w", id, err)
	}
	return deleted, nil
}
