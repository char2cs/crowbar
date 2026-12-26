package export

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func encodeError(err error) types.Error {
	failure := problem.AsError(err)
	switch failure.Kind {
	case problem.KindRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case problem.KindNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case problem.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case problem.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case problem.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case problem.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case problem.KindTimeout:
		return types.ErrorTimeout()
	case problem.KindCancelled:
		return types.ErrorCancelled()
	case problem.KindFull:
		return types.ErrorFull()
	case problem.KindFailed:
		return types.ErrorFailed(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}
