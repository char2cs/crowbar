package command

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func StoreIntent(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
	intent Intent,
) error {
	_, err := mutate(ctx, ops, clock, id, storing(intent))
	return err
}

func storing(
	intent Intent,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if op.State == domainoperation.Succeeded || op.State == domainoperation.Cancelled {
			return op, fmt.Errorf("operation %s: cannot store intent while %s: %w", op.ID, op.State, problem.ErrConflict)
		}
		op.Origin = intent.Origin
		op.Action = cloneAction(intent.Action)
		op.Consent = intent.Consent
		op.ResumeConsent = intent.ResumeConsent
		return touched(op, now), nil
	}
}

func cloneAction(
	action *domainoperation.Action,
) *domainoperation.Action {
	if action == nil {
		return nil
	}
	copied := *action
	copied.Values = append([]byte(nil), action.Values...)
	return &copied
}
