package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (e *Executor[T]) Import(
	ctx context.Context,
	imported space.Space,
) error {
	if imported.ID == "" {
		return fmt.Errorf("space: import: id is empty: %w", problem.ErrInvalidArgument)
	}
	return e.unit.Atomically(ctx, func(tx T) error {
		all, err := tx.All(ctx)
		if err != nil {
			return fmt.Errorf("space: import %s: %w", imported.ID, err)
		}
		if _, err := find(all, imported.ID); err == nil {
			return nil
		}
		return write(ctx, tx, imported)
	})
}
