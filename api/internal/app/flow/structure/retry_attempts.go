package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type RetryAttempts interface {
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		domain.IdempotencyKey,
		error,
	)
}
