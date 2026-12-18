package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const unknownFailure = "guest returned an unknown error"

func wireFailure(
	wired wit.Error,
) (
	err error,
) {
	switch value := wired.(type) {
	case wit.ErrorDenied:
		return wireDenied(value.Value)
	case wit.ErrorUnavailable:
		return model.Unavailable{Reason: value.Value}
	case wit.ErrorInvalid:
		return model.Invalid{Reason: value.Value}
	case wit.ErrorNotFound:
		return model.NotFound{What: value.Value}
	case wit.ErrorConflict:
		return model.Conflict{Revision: value.Value}
	case wit.ErrorTimeout:
		return model.ErrTimeout
	case wit.ErrorCancelled:
		return model.ErrCancelled
	case wit.ErrorFailed:
		return model.Failed{Reason: value.Value}
	case wit.ErrorFull:
		return model.ErrFull
	}
	return model.Failed{Reason: unknownFailure}
}

func wireDenied(
	denial wit.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case wit.DenialRefused:
		return model.Denied{Denial: model.Refused{Reason: value.Value}}
	case wit.DenialNeedsApproval:
		return model.Denied{Denial: model.NeedsApproval{Grant: value.Value}}
	}
	return model.Failed{Reason: unknownFailure}
}
