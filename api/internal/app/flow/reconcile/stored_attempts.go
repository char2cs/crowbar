package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

type StoredAttempts interface {
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		idempotency.Key,
		error,
	)
}
