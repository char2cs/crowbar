package exporter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

const (
	timedOutReason   = "timed out"
	unapprovedReason = "%s needs approval in Settings › Extensions"
	offReason        = "%s is off"
	crashedReason    = "%s could not finish this request: %s"
	stoppedRecord    = "extension call stopped"
	lapseFailure     = "contract: lapse operation %s: %w"
)

type lapsingInstance struct {
	guest.Instance
	calls  callstate.States
	leases lapser
	owner  string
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
	var ended error
	hooked := ending.With(ctx, func(cause error) error {
		ended = i.lapse(ctx, cause)
		return ended
	})
	results, err = i.Instance.Call(hooked, export, args...)
	if err == nil {
		return results, nil
	}
	said := i.said(err)
	var trap *crash.Error
	if errors.As(err, &trap) {
		slog.ErrorContext(ctx, stoppedRecord, "extension", i.owner, "export", export, "error", trap.Cause)
	}
	if errors.Is(said, ended) {
		ended = nil
	}
	return results, errors.Join(said, ended, i.lapse(ctx, err))
}

func (i lapsingInstance) said(
	cause error,
) error {
	var trap *crash.Error
	if !errors.As(cause, &trap) {
		return cause
	}
	if unapproved(cause) {
		return i.refusal(problem.NeedsApproval, unapprovedReason)
	}
	var off verdict.Off
	if errors.As(cause, &off) {
		return i.refusal(problem.Unavailable, offReason)
	}
	return stoppedCall{said: fmt.Sprintf(crashedReason, i.name, trap.Kind()), cause: cause}
}

func (i lapsingInstance) refusal(
	code problem.Code,
	reason string,
) *problem.Error {
	return &problem.Error{
		Code:    code,
		Message: fmt.Sprintf(reason, i.name),
		Data:    map[string]any{problem.ExtensionDataKey: i.owner},
	}
}

func unapproved(
	cause error,
) bool {
	var missing verdict.Unapproved
	return errors.As(cause, &missing) || errors.Is(cause, verdict.ErrNeedsApproval)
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
	err := i.leases.Lapse(context.WithoutCancel(ctx), id, i.failure(cause))
	if err == nil || problem.CodeOf(err) == problem.Conflict {
		return nil
	}
	return fmt.Errorf(lapseFailure, id, err)
}

func (i lapsingInstance) failure(
	cause error,
) problem.Problem {
	if unapproved(cause) {
		return problem.Of(i.refusal(problem.NeedsApproval, unapprovedReason))
	}
	said := i.said(cause)
	if budget.Expired(cause) {
		return problem.Problem{Code: problem.Timeout, Message: timeoutMessage(cause, said)}
	}
	failure := problem.Of(said)
	failure.Message = said.Error()
	return failure
}

func timeoutMessage(
	cause error,
	said error,
) string {
	var trap *crash.Error
	if errors.As(cause, &trap) {
		return said.Error()
	}
	return timedOutReason
}
