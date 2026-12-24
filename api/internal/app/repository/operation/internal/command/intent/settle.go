package intent

import (
	"context"
	"fmt"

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
