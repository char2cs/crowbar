package dismiss

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func DismissFailed(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	kind domainoperation.Kind,
	subject fact.Subject,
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
	subject fact.Subject,
) error {
	all, err := tx.All(ctx)
	if err != nil {
		return err
	}
	for _, op := range all {
		if !isUndismissedFailure(op, kind, subject) {
			continue
		}
		if _, err := txpkg.Persist(ctx, tx, dismissedFailure(op, now)); err != nil {
			return fmt.Errorf("repository/operation: dismiss failed: %w", err)
		}
	}
	return nil
}

func isUndismissedFailure(
	op domainoperation.Operation,
	kind domainoperation.Kind,
	subject fact.Subject,
) bool {
	return op.Kind == kind && fact.SubjectOf(op) == subject && op.State.Retryable() && !op.Dismissed
}

func dismissedFailure(
	op domainoperation.Operation,
	now time.Time,
) domainoperation.Operation {
	op.Dismissed = true
	return txpkg.Touched(op, now)
}
