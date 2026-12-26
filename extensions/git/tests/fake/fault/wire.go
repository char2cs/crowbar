package fault

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func Wire(err error) types.Error {
	var failure Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case KindConflict:
		return types.ErrorConflict(failure.Revision)
	case KindTimeout:
		return types.ErrorTimeout()
	case KindCancelled:
		return types.ErrorCancelled()
	case KindFull:
		return types.ErrorFull()
	case KindFailed:
	}
	return types.ErrorFailed(failure.Message)
}
