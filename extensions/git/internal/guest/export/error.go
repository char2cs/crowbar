package export

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func encodeError(err error) types.Error {
	failure := guest.AsError(err)
	switch failure.Kind {
	case guest.KindRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case guest.KindNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case guest.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case guest.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case guest.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case guest.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case guest.KindTimeout:
		return types.ErrorTimeout()
	case guest.KindCancelled:
		return types.ErrorCancelled()
	case guest.KindFull:
		return types.ErrorFull()
	case guest.KindFailed:
		return types.ErrorFailed(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}
