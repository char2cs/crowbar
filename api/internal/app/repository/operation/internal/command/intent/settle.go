package intent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func (k *Keeper) Settle(
	ctx context.Context,
	id string,
	act func(domainoperation.Operation) error,
) error {
	release, err := k.hold(ctx)
	if err != nil {
		return fmt.Errorf("repository/operation: settle %s: %w", id, err)
	}
	defer release()
	op, err := k.rows.ByID(ctx, id)
	if err != nil {
		return fmt.Errorf("repository/operation: settle %s: %w", id, err)
	}
	if op == nil {
		return nil
	}
	return act(*op)
}

func (k *Keeper) hold(
	ctx context.Context,
) (
	release func(),
	err error,
) {
	select {
	case k.gate <- struct{}{}:
		return func() { <-k.gate }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (k *Keeper) During(
	ctx context.Context,
	id string,
	attempt int,
	act func() error,
) error {
	return k.Settle(ctx, id, func(op domainoperation.Operation) error {
		if op.Attempt != attempt {
			return fmt.Errorf("repository/operation: %s: attempt %d is over: %w", id, attempt, problem.ErrConflict)
		}
		return act()
	})
}
