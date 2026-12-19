package fault

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

func Wire(err error) types.Error {
	var failure domainfault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case domainfault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case domainfault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case domainfault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case domainfault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case domainfault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case domainfault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case domainfault.KindTimeout:
		return types.ErrorTimeout()
	case domainfault.KindCancelled:
		return types.ErrorCancelled()
	case domainfault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}
