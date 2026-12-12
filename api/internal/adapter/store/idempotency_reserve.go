package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (s *IdempotencyStore) Reserve(
	ctx context.Context,
	client string,
	key string,
) (
	outcome domain.IdempotencyOutcome,
	err error,
) {
	begin, err := s.Begin(ctx, client, key, "")
	if err != nil {
		return domain.IdempotencyOutcome{}, fmt.Errorf("idempotency: reserve: %w", err)
	}
	return domain.IdempotencyOutcome{State: stateOf(begin.State), Result: begin.Result}, nil
}

func stateOf(
	state IdempotencyState,
) (
	mapped domain.IdempotencyState,
) {
	switch state {
	case IdempotencyCompleted:
		return domain.IdempotencyCompleted
	case IdempotencyPending:
		return domain.IdempotencyPending
	case IdempotencyReserved:
		return domain.IdempotencyReserved
	default:
		return domain.IdempotencyReserved
	}
}
