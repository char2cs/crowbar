package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func foldersFailure(
	err error,
) (
	wired wittypes.Error,
) {
	var conflict model.Conflict
	var denied model.Denied
	switch {
	case errors.As(err, &conflict):
		return wittypes.ErrorConflict{Value: conflict.Revision}
	case errors.As(err, &denied):
		return deniedFailure(denied)
	case errors.Is(err, model.ErrFull):
		return wittypes.ErrorFull{}
	case errors.Is(err, model.ErrTimeout):
		return wittypes.ErrorTimeout{}
	case errors.Is(err, model.ErrCancelled):
		return wittypes.ErrorCancelled{}
	}
	return codedFailure(err)
}

func deniedFailure(
	denied model.Denied,
) (
	wired wittypes.Error,
) {
	var needsApproval model.NeedsApproval
	var refused model.Refused
	switch {
	case errors.As(denied, &needsApproval):
		return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: needsApproval.Grant}}
	case errors.As(denied, &refused):
		return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: refused.Reason}}
	}
	return wittypes.ErrorFailed{Value: denied.Error()}
}

func codedFailure(
	err error,
) (
	wired wittypes.Error,
) {
	reason := err.Error()
	code := problem.CodeOf(err)
	if code == problem.InvalidArgument {
		return wittypes.ErrorInvalid{Value: reason}
	}
	if code == problem.NotFound {
		return wittypes.ErrorNotFound{Value: reason}
	}
	if code == problem.Forbidden || code == problem.OperationRunning {
		return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
	}
	if code == problem.Unavailable {
		return wittypes.ErrorUnavailable{Value: reason}
	}
	return wittypes.ErrorFailed{Value: reason}
}
