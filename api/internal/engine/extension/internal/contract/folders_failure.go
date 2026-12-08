package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func foldersFailure(
	err error,
) (
	wired runtime.Error,
) {
	var conflict model.Conflict
	var denied model.Denied
	switch {
	case errors.As(err, &conflict):
		return runtime.ErrorConflict{Value: conflict.Revision}
	case errors.As(err, &denied):
		return deniedFailure(denied)
	case errors.Is(err, model.ErrFull):
		return runtime.ErrorFull{}
	case errors.Is(err, model.ErrTimeout):
		return runtime.ErrorTimeout{}
	case errors.Is(err, model.ErrCancelled):
		return runtime.ErrorCancelled{}
	}
	return codedFailure(err)
}

func deniedFailure(
	denied model.Denied,
) (
	wired runtime.Error,
) {
	var needsApproval model.NeedsApproval
	var refused model.Refused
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
