package command

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func DismissFailed(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	kind domainoperation.Kind,
	subject Subject,
) error {
	now := clock.Now()
	detached := context.WithoutCancel(ctx)
	return ops.Atomically(detached, func(tx store.Tx) error {
		return dismissFailed(detached, tx, now, kind, subject)
	})
}

func dismissFailed(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	kind domainoperation.Kind,
	subject Subject,
) error {
	all, err := tx.All(ctx)
	if err != nil {
		return err
	}
	for _, op := range all {
		if !isUndismissedFailure(op, kind, subject) {
			continue
		}
		if _, err := persist(ctx, tx, dismissedFailure(op, now)); err != nil {
			return fmt.Errorf("repository/operation: dismiss failed: %w", err)
		}
	}
	return nil
}

func isUndismissedFailure(
	op domainoperation.Operation,
	kind domainoperation.Kind,
	subject Subject,
) bool {
	return op.Kind == kind && subjectOf(op) == subject && op.State.Retryable() && !op.Dismissed
}

func dismissedFailure(
	op domainoperation.Operation,
	now time.Time,
) domainoperation.Operation {
	op.Dismissed = true
	return touched(op, now)
}
