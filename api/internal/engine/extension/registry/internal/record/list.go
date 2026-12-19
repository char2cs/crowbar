package record

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

func (r *Repository) List(
	ctx context.Context,
) (
	listed []*Record,
	err error,
) {
	err = r.writes.Atomically(ctx, func(
		tx port.StoreTx[Record, extension.ID],
	) error {
		all, findErr := tx.FindAll(ctx)
		if findErr != nil {
			return findErr
		}
		for index := range all {
			listed = append(listed, &all[index])
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("record: list: %w", err)
	}
	return listed, nil
}
