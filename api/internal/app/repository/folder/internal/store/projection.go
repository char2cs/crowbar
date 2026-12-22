package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/write"
)

var ErrNativeTx = errors.New("folder store: transaction has no sql handle")

func Project(
	ctx context.Context,
	tx models.Tx,
	evt models.Event[ledger.Aggregate],
) error {
	conn, ok := tx.Native().(*sql.Tx)
	if !ok {
		return fmt.Errorf("%w: %T", ErrNativeTx, tx.Native())
	}
	before, after := evt.PreviousAggregate, evt.Aggregate
	space := cmp.Or(after.Space, before.Space)
	changes := ledger.DiffFolders(before, after)
	steps := []func() error{
		func() error { return write.Revision(ctx, conn, space, evt.Version) },
		func() error { return write.Folders(ctx, conn, after, changes) },
		func() error { return write.Placements(ctx, conn, before, after) },
		func() error { return write.Allocations(ctx, conn, before, after) },
		func() error { return ledger.AppendFacts(ctx, tx, space, evt.Version, changes) },
		func() error {
			return ledger.AppendThreadMoves(ctx, tx, space, evt.Version, ledger.DiffThreads(before, after))
		},
		func() error {
			return ledger.AppendThreadPlacements(ctx, tx, space, evt.Version, ledger.DiffPlacements(before, after))
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return fmt.Errorf("folder store: project %s v%d: %w", space, evt.Version, err)
		}
	}
	return nil
}
