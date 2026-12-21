package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
		return fault.Unavailable{Reason: value.Value}
	case wittypes.ErrorInvalid:
		return fault.Invalid{Reason: value.Value}
	case wittypes.ErrorNotFound:
		return fault.NotFound{What: value.Value}
	case wittypes.ErrorConflict:
		return storageop.Conflict{Revision: value.Value}
	case wittypes.ErrorTimeout:
		return fault.ErrTimeout
	case wittypes.ErrorCancelled:
		return fault.ErrCancelled
	case wittypes.ErrorFailed:
		return fault.Failed{Reason: value.Value}
	case wittypes.ErrorFull:
		return ceiling.ErrFull
	}
	return fault.Failed{Reason: unknownFailure}
}

func wireDenied(
	denial wittypes.Denial,
) (
	err error,
) {
	switch value := denial.(type) {
	case wittypes.DenialRefused:
		return verdict.Denied{Denial: verdict.Refused{Reason: value.Value}}
	case wittypes.DenialNeedsApproval:
		return verdict.Denied{Denial: verdict.NeedsApproval{Grant: value.Value}}
	}
	return fault.Failed{Reason: unknownFailure}
}
