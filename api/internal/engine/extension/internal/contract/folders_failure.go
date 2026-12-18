package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func foldersFailure(
	err error,
) (
	wired wit.Error,
) {
	var conflict model.Conflict
	var denied model.Denied
	switch {
	case errors.As(err, &conflict):
		return wit.ErrorConflict{Value: conflict.Revision}
	case errors.As(err, &denied):
		return deniedFailure(denied)
	case errors.Is(err, model.ErrFull):
		return wit.ErrorFull{}
	case errors.Is(err, model.ErrTimeout):
		return wit.ErrorTimeout{}
	case errors.Is(err, model.ErrCancelled):
		return wit.ErrorCancelled{}
	}
	return codedFailure(err)
}

func deniedFailure(
	denied model.Denied,
) (
	wired wit.Error,
) {
	var needsApproval model.NeedsApproval
	var refused model.Refused
	switch {
	case errors.As(denied, &needsApproval):
		return wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: needsApproval.Grant}}
	case errors.As(denied, &refused):
		return wit.ErrorDenied{Value: wit.DenialRefused{Value: refused.Reason}}
	}
	return wit.ErrorFailed{Value: denied.Error()}
}

func codedFailure(
	err error,
) (
	wired wit.Error,
) {
	reason := err.Error()
	code := problem.CodeOf(err)
	if code == problem.InvalidArgument {
		return wit.ErrorInvalid{Value: reason}
	}
	if code == problem.NotFound {
		return wit.ErrorNotFound{Value: reason}
	}
	if code == problem.Forbidden || code == problem.OperationRunning {
		return wit.ErrorDenied{Value: wit.DenialRefused{Value: reason}}
	}
	if code == problem.Unavailable {
		return wit.ErrorUnavailable{Value: reason}
	}
	return wit.ErrorFailed{Value: reason}
}
