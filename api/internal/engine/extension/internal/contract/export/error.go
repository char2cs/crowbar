package export

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
		return fault.Unavailable{Reason: value.Value}
	case runtime.ErrorInvalid:
		return fault.Invalid{Reason: value.Value}
	case runtime.ErrorNotFound:
		return fault.NotFound{What: value.Value}
	case runtime.ErrorConflict:
		return fault.Conflict{Revision: value.Value}
	case runtime.ErrorTimeout:
		return ceiling.ErrTimeout
	case runtime.ErrorCancelled:
		return fault.ErrCancelled
	case runtime.ErrorFailed:
		return fault.Failed{Reason: value.Value}
	case runtime.ErrorFull:
		return ceiling.ErrFull
	}
	return fault.Failed{Reason: unknownFailure}
}

func wireDenied(
	denial runtime.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case runtime.DenialRefused:
		return verdict.Denied{Denial: verdict.Refused{Reason: value.Value}}
	case runtime.DenialNeedsApproval:
		return verdict.Denied{Denial: verdict.NeedsApproval{Grant: value.Value}}
	}
	return fault.Failed{Reason: unknownFailure}
}
