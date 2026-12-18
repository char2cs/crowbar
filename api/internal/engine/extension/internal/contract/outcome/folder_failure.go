package outcome

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func FoldersFailure(
	err error,
) (
	wired runtime.Error,
) {
	var conflict fault.Conflict
	var denied verdict.Denied
	switch {
	case errors.As(err, &conflict):
		return runtime.ErrorConflict{Value: conflict.Revision}
	case errors.As(err, &denied):
		return deniedFailure(denied)
	case errors.Is(err, ceiling.ErrFull):
		return runtime.ErrorFull{}
	case errors.Is(err, ceiling.ErrTimeout):
		return runtime.ErrorTimeout{}
	case errors.Is(err, fault.ErrCancelled):
		return runtime.ErrorCancelled{}
	}
	return codedFailure(err)
}

func deniedFailure(
	denied verdict.Denied,
) (
	wired runtime.Error,
) {
	var needsApproval verdict.NeedsApproval
	var refused verdict.Refused
	switch {
	case errors.As(denied, &needsApproval):
		return runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: needsApproval.Grant}}
	case errors.As(denied, &refused):
		return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: refused.Reason}}
	}
	return runtime.ErrorFailed{Value: denied.Error()}
}

func codedFailure(
	err error,
) (
	wired runtime.Error,
) {
	reason := err.Error()
	code := problem.CodeOf(err)
	if code == problem.InvalidArgument {
		return runtime.ErrorInvalid{Value: reason}
	}
	if code == problem.NotFound {
		return runtime.ErrorNotFound{Value: reason}
	}
	if code == problem.Forbidden || code == problem.OperationRunning {
		return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: reason}}
	}
	if code == problem.Unavailable {
		return runtime.ErrorUnavailable{Value: reason}
	}
	return runtime.ErrorFailed{Value: reason}
}
