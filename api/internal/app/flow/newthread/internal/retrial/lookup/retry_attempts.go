package lookup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
)

type RetryAttempts interface {
	input.Attempts
	Settle(
		ctx context.Context,
		id string,
		act func(domainoperation.Operation) error,
	) error
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		idempotency.Key,
		error,
	)
}
