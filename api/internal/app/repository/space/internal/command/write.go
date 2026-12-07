package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func writeAll(
	ctx context.Context,
	tx Tx,
	spaces []space.Space,
) error {
	for _, s := range spaces {
		if err := write(ctx, tx, s); err != nil {
			return err
		}
	}
	return nil
}

func write(
	ctx context.Context,
	tx Tx,
	s space.Space,
) error {
	if err := tx.Save(ctx, s); err != nil {
		return fmt.Errorf("space: write %s: %w", s.ID, err)
	}
	return nil
}
