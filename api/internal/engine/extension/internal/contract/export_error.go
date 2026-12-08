package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const unknownFailure = "guest returned an unknown error"

func wireFailure(
	wired runtime.Error,
) (
	err error,
) {
	switch value := wired.(type) {
	case runtime.ErrorDenied:
		return wireDenied(value.Value)
	case runtime.ErrorUnavailable:
		return model.Unavailable{Reason: value.Value}
	case runtime.ErrorInvalid:
		return model.Invalid{Reason: value.Value}
	case runtime.ErrorNotFound:
		return model.NotFound{What: value.Value}
	case runtime.ErrorConflict:
		return model.Conflict{Revision: value.Value}
	case runtime.ErrorTimeout:
		return model.ErrTimeout
	case runtime.ErrorCancelled:
		return model.ErrCancelled
	case runtime.ErrorFailed:
		return model.Failed{Reason: value.Value}
	case runtime.ErrorFull:
		return model.ErrFull
	}
	return model.Failed{Reason: unknownFailure}
}

func wireDenied(
	denial runtime.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case runtime.DenialRefused:
		return model.Denied{Denial: model.Refused{Reason: value.Value}}
	case runtime.DenialNeedsApproval:
		return model.Denied{Denial: model.NeedsApproval{Grant: value.Value}}
	}
	return model.Failed{Reason: unknownFailure}
}
