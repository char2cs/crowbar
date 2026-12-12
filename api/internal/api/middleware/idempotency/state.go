package idempotency

import "github.com/char2cs/crowbar/api/internal/domain"

type State = domain.IdempotencyState

const (
	Reserved  = domain.IdempotencyReserved
	Pending   = domain.IdempotencyPending
	Completed = domain.IdempotencyCompleted
)
