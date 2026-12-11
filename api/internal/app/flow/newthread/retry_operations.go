package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetryOperations interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		domain.IdempotencyKey,
		error,
	)
}
