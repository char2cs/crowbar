package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/char2cs/asynx/models"
)

var ErrNativeTx = errors.New("folder store: transaction has no sql handle")

func Project(
	ctx context.Context,
	tx models.Tx,
	evt models.Event[Aggregate],
) error {
	conn, ok := tx.Native().(*sql.Tx)
	if !ok {
		return fmt.Errorf("%w: %T", ErrNativeTx, tx.Native())
	}
	before, after := evt.PreviousAggregate, evt.Aggregate
	space := cmp.Or(after.Space, before.Space)
	changes := diffFolders(before, after)
	steps := []func() error{
		func() error { return writeRevision(ctx, conn, space, evt.Version) },
		func() error { return writeFolders(ctx, conn, after, changes) },
		func() error { return writePlacements(ctx, conn, before, after) },
		func() error { return writeAllocations(ctx, conn, before, after) },
		func() error { return appendFacts(ctx, tx, space, evt.Version, changes) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return fmt.Errorf("folder store: project %s v%d: %w", space, evt.Version, err)
		}
	}
	return nil
}
