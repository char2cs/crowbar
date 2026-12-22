package exporter

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

const (
	timedOutReason   = "timed out"
	unapprovedReason = "%s needs approval in Settings › Extensions"
	lapseFailure     = "contract: lapse operation %s: %w"
)

type lapsingInstance struct {
	guest.Instance
	calls  callstate.States
	leases lapser
	name   string
}

func (i lapsingInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	ending := containment.WithEnding(ctx, func(cause error) error {
		return i.lapse(ctx, cause)
	})
	results, err = i.Instance.Call(ending, export, args...)
	if err == nil {
		return results, nil
	}
	return results, errors.Join(err, i.lapse(ctx, err))
}

func (i lapsingInstance) lapse(
	ctx context.Context,
	cause error,
) error {
	var failures []error
	for _, id := range i.calls.TakeOperations(ctx) {
		failures = append(failures, i.lapseOne(ctx, id, cause))
	}
	return errors.Join(failures...)
}

func (i lapsingInstance) lapseOne(
	ctx context.Context,
	id string,
	cause error,
) error {
	err := i.leases.Lapse(context.WithoutCancel(ctx), id, i.reason(cause))
	if err == nil || problem.CodeOf(err) == problem.Conflict {
		return nil
	}
	return fmt.Errorf(lapseFailure, id, err)
}

func (i lapsingInstance) reason(
	cause error,
) string {
	var unapproved verdict.Unapproved
	if errors.As(cause, &unapproved) {
		return fmt.Sprintf(unapprovedReason, i.name)
	}
	if budget.Expired(cause) {
		return timedOutReason
	}
	return cause.Error()
}
