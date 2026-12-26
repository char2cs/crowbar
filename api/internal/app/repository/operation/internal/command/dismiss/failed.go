package dismiss

import (
	"context"
	"fmt"
	"slices"
	"time"

	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

func Failed(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	kind domainoperation.Kind,
	subject fact.Subject,
) error {
	detached := context.WithoutCancel(ctx)
	candidates, err := ops.Retryable(detached, kind, subject.Thread)
	if err != nil {
		return err
	}
	matching := slices.DeleteFunc(candidates, func(op domainoperation.Operation) bool {
		return !isUndismissedFailure(op, kind, subject)
	})
	if len(matching) == 0 {
		return nil
	}
	now := clock.Now()
	return ops.Atomically(detached, func(tx store.Tx) error {
		return dismissAll(detached, tx, now, kind, subject, matching)
	})
}

func dismissAll(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	kind domainoperation.Kind,
	subject fact.Subject,
	matching []domainoperation.Operation,
) error {
	for _, candidate := range matching {
		if err := dismissOne(ctx, tx, now, kind, subject, candidate.ID); err != nil {
			return err
		}
	}
	return nil
}

func dismissOne(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	kind domainoperation.Kind,
	subject fact.Subject,
	id string,
) error {
	op, err := tx.Find(ctx, id)
	if err != nil {
		return err
	}
	stale := op == nil || !isUndismissedFailure(*op, kind, subject)
	if stale {
		return nil
	}
	if _, err := txpkg.Persist(ctx, tx, dismissedFailure(*op, now)); err != nil {
		return fmt.Errorf("repository/operation: dismiss failed: %w", err)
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
