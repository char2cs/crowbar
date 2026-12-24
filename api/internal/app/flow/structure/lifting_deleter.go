package structure

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type liftingDeleter struct {
	threads interface {
		Get(
			ctx context.Context,
			id domainthread.ID,
		) (
			threadview.Info,
			error,
		)
		Delete(
			ctx context.Context,
			id domainthread.ID,
		) (
			[]string,
			error,
		)
	}
	rows interface {
		Drop(
			ctx context.Context,
			space string,
			id domainthread.ID,
			working threadview.Working,
		) error
	}
	working threadview.Working
}

func NewThreadDeleter(
	threads interface {
		Get(
			ctx context.Context,
			id domainthread.ID,
		) (
			threadview.Info,
			error,
		)
		Delete(
			ctx context.Context,
			id domainthread.ID,
		) (
			[]string,
			error,
		)
	},
	rows interface {
		Drop(
			ctx context.Context,
			space string,
			id domainthread.ID,
			working threadview.Working,
		) error
	},
	working threadview.Working,
) ThreadDeleter {
	return &liftingDeleter{threads: threads, rows: rows, working: working}
}

func (d *liftingDeleter) Delete(
	ctx context.Context,
	id domainthread.ID,
) error {
	held, err := d.threads.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("structure: delete thread %s: read: %w", id, err)
	}
	taken, err := d.threads.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("structure: delete thread %s: %w", id, err)
	}
	var failures []error
	for _, gone := range taken {
		if err := d.rows.Drop(ctx, held.SpaceID, domainthread.ID(gone), d.working); err != nil {
			failures = append(failures, fmt.Errorf("structure: delete thread %s: drop row of %s: %w", id, gone, err))
		}
	}
	return errors.Join(failures...)
}
