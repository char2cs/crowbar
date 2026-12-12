package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
)

func (s *IdempotencyStore) Reserve(
	ctx context.Context,
	client string,
	key string,
) (
	outcome idempotency.Outcome,
	err error,
) {
	begin, err := s.Begin(ctx, client, key, "")
	if err != nil {
		return idempotency.Outcome{}, fmt.Errorf("idempotency: reserve: %w", err)
	}
	return idempotency.Outcome{State: stateOf(begin.State), Result: begin.Result}, nil
}

func stateOf(
	state IdempotencyState,
) (
	mapped idempotency.State,
) {
	switch state {
	case IdempotencyCompleted:
		return idempotency.Completed
	case IdempotencyPending:
		return idempotency.Pending
	case IdempotencyReserved:
		return idempotency.Reserved
	default:
		return idempotency.Reserved
	}
}
