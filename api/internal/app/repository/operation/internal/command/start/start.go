package start

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	intentpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Start(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	spec fact.Spec,
) (
	op domainoperation.Operation,
	err error,
) {
	id, err := operationID(spec.ID)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	now := clock.Now()
	return txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return start(ctx, tx, now, id, spec)
	})
}

func start(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	id string,
	spec fact.Spec,
) (
	op domainoperation.Operation,
	err error,
) {
	found, err := tx.Find(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	if found != nil && !found.Rejected() {
		return known(*found, spec)
	}
	if err := refuseBusy(ctx, tx, spec); err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: start: %w", err)
	}
	accepted := created(id, spec, now)
	if found != nil {
		accepted.Version = found.Version
	}
	running, err := accepted.Start(now)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: start: %w", err)
	}
	return txpkg.Persist(ctx, tx, running)
}

func operationID(
	key string,
) (
	id string,
	err error,
) {
	if key == "" {
		return uuid.NewString(), nil
	}
	if _, err := uuid.Parse(key); err != nil {
		return "", &problem.Error{
			Code:    problem.InvalidArgument,
			Message: "operation id " + key + " is not a UUID",
			Err:     err,
		}
	}
	return key, nil
}

func created(
	id string,
	spec fact.Spec,
	now time.Time,
) (
	op domainoperation.Operation,
) {
	return withIntent(domainoperation.Operation{
		ID:        id,
		Kind:      spec.Kind,
		Label:     spec.Label,
		Space:     spec.Subject.Space,
		Folder:    spec.Subject.Folder,
		Thread:    spec.Subject.Thread,
		State:     domainoperation.Accepted,
		Items:     append([]domainoperation.Item{}, spec.Items...),
		Origin:    spec.Origin,
		CreatedAt: now,
		UpdatedAt: now,
	}, spec.Intent)
}

func withIntent(
	op domainoperation.Operation,
	intent *fact.Intent,
) (
	held domainoperation.Operation,
) {
	if intent == nil {
		return op
	}
	op.Origin = intent.Origin
	op.Action = intentpkg.CloneAction(intent.Action)
	op.Consent = intent.Consent
	op.ResumeConsent = intent.ResumeConsent
	return op
}

func known(
	existing domainoperation.Operation,
	spec fact.Spec,
) (
	op domainoperation.Operation,
	err error,
) {
	if existing.Kind == spec.Kind && fact.SubjectOf(existing) == spec.Subject {
		return existing, nil
	}
	return domainoperation.Operation{}, &problem.Error{
		Code:    problem.OperationIDConflict,
		Message: fmt.Sprintf("operation %s is a %s of space %s", existing.ID, existing.Kind, existing.Space),
	}
}

func refuseBusy(
	ctx context.Context,
	tx store.Tx,
	spec fact.Spec,
) error {
	all, err := tx.All(ctx)
	if err != nil {
		return err
	}
	holder := slices.IndexFunc(all, func(op domainoperation.Operation) bool {
		return holds(op, spec)
	})
	if holder < 0 {
		return nil
	}
	return &problem.Error{
		Code:    problem.OperationRunning,
		Message: fmt.Sprintf("%s is busy with operation %s", all[holder].Kind, all[holder].ID),
	}
}

func holds(
	op domainoperation.Operation,
	spec fact.Spec,
) bool {
	return op.State.Open() && op.Kind == spec.Kind && fact.SubjectOf(op) == spec.Subject
}
