package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type StoredAttempts interface {
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		domain.IdempotencyKey,
		error,
	)
}
