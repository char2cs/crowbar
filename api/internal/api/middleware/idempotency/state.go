package idempotency

import (
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

type State = idempotency.State

const (
	Reserved  = idempotency.Reserved
	Pending   = idempotency.Pending
	Completed = idempotency.Completed
)
