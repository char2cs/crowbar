package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const unknownFailure = "guest returned an unknown error"

func wireFailure(
	wired wittypes.Error,
) (
	err error,
) {
	switch value := wired.(type) {
	case wittypes.ErrorDenied:
		return wireDenied(value.Value)
	case wittypes.ErrorUnavailable:
		return model.Unavailable{Reason: value.Value}
	case wittypes.ErrorInvalid:
		return model.Invalid{Reason: value.Value}
	case wittypes.ErrorNotFound:
		return model.NotFound{What: value.Value}
	case wittypes.ErrorConflict:
		return model.Conflict{Revision: value.Value}
	case wittypes.ErrorTimeout:
		return model.ErrTimeout
	case wittypes.ErrorCancelled:
		return model.ErrCancelled
	case wittypes.ErrorFailed:
		return model.Failed{Reason: value.Value}
	case wittypes.ErrorFull:
		return model.ErrFull
	}
	return model.Failed{Reason: unknownFailure}
}

func wireDenied(
	denial wittypes.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case wittypes.DenialRefused:
		return model.Denied{Denial: model.Refused{Reason: value.Value}}
	case wittypes.DenialNeedsApproval:
		return model.Denied{Denial: model.NeedsApproval{Grant: value.Value}}
	}
	return model.Failed{Reason: unknownFailure}
}
