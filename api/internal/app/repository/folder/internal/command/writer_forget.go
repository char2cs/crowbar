package command

import (
	"context"
	"errors"
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

func (w *Writer) Forget(
	ctx context.Context,
	space string,
) error {
	held, err := w.rows.Get(ctx, space)
	if err != nil {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	err = w.ax.Forget(ctx, space)
	if err != nil && !errors.Is(err, asynxModels.ErrValidation) {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	if err = w.rows.Purge(ctx, space); err != nil {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	w.collect(ctx, blobRefs(held.Tree))
	return nil
}
