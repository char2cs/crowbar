package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetryOperations interface {
	Snapshot(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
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
