package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func foldersFailure(
	err error,
) (
	wired wittypes.Error,
) {
	var conflict storageop.Conflict
	var denied verdict.Denied
	switch {
	case errors.As(err, &conflict):
		return wittypes.ErrorConflict{Value: conflict.Revision}
	case errors.As(err, &denied):
		return deniedFailure(denied)
	case errors.Is(err, ceiling.ErrFull):
		return wittypes.ErrorFull{}
	case errors.Is(err, fault.ErrTimeout):
		return wittypes.ErrorTimeout{}
	case errors.Is(err, fault.ErrCancelled):
		return wittypes.ErrorCancelled{}
	}
	return codedFailure(err)
}

func deniedFailure(
	denied verdict.Denied,
) (
	wired wittypes.Error,
) {
	var needsApproval verdict.NeedsApproval
	var refused verdict.Refused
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
