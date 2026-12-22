package intent

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func StoreIntent(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	intent fact.Intent,
) error {
	_, err := tx.Mutate(ctx, ops, clock, id, storing(intent))
	return err
}

func storing(
	intent fact.Intent,
) tx.Change {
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
		op.Action = CloneAction(intent.Action)
		op.Consent = intent.Consent
		op.ResumeConsent = intent.ResumeConsent
		return tx.Touched(op, now), nil
	}
}

func CloneAction(
	action *call.Action,
) *call.Action {
	if action == nil {
		return nil
	}
	copied := *action
	copied.Values = append([]byte(nil), action.Values...)
	return &copied
}
