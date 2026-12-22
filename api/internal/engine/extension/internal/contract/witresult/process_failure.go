package witresult

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func BrokerFailed[O any](
	err error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Err: wireImportError(err), Failed: true}
}

func ImportResult[O any](
	ok O,
	err error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	if err != nil {
		return BrokerFailed[O](err)
	}
	return Succeeded(ok)
}

func wireImportError(
	err error,
) (
	wired wittypes.Error,
) {
	wired, typed := wireTyped(err)
	if typed {
		return wired
	}
	switch {
	case errors.Is(err, fault.ErrCancelled), errors.Is(err, context.Canceled):
		return wittypes.ErrorCancelled{}
	case errors.Is(err, fault.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return wittypes.ErrorTimeout{}
	case errors.Is(err, ceiling.ErrFull):
		return wittypes.ErrorFull{}
	}
	return wireCoded(err)
}

func wireTyped(
	err error,
) (
	wired wittypes.Error,
	typed bool,
) {
	var denied verdict.Denied
	var invalid fault.Invalid
	var unavailable fault.Unavailable
	var notFound fault.NotFound
	var failure fault.Failed
	switch {
	case errors.As(err, &denied):
		return wittypes.ErrorDenied{Value: wireDenial(denied.Denial)}, true
	case errors.As(err, &invalid):
		return wittypes.ErrorInvalid{Value: invalid.Reason}, true
	case errors.As(err, &unavailable):
		return wittypes.ErrorUnavailable{Value: unavailable.Reason}, true
	case errors.As(err, &notFound):
		return wittypes.ErrorNotFound{Value: notFound.What}, true
	case errors.As(err, &failure):
		return wittypes.ErrorFailed{Value: failure.Reason}, true
	}
	return nil, false
}

func wireCoded(
	err error,
) (
	wired wittypes.Error,
) {
	code := problem.CodeOf(err)
	if code == problem.NeedsApproval {
		return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: err.Error()}}
	}
	if code == problem.Forbidden {
		return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: err.Error()}}
	}
	if code == problem.InvalidArgument || code == problem.TooLarge {
		return wittypes.ErrorInvalid{Value: err.Error()}
	}
	if code == problem.NotFound {
		return wittypes.ErrorNotFound{Value: err.Error()}
	}
	if code == problem.Unavailable {
		return wittypes.ErrorUnavailable{Value: err.Error()}
	}
	return wittypes.ErrorFailed{Value: err.Error()}
}

func wireDenial(
	denial verdict.Denial,
) (
	wired wittypes.Denial,
) {
	if errors.Is(denial, verdict.ErrNeedsApproval) {
		return wittypes.DenialNeedsApproval{Value: denial.Detail()}
	}
	return wittypes.DenialRefused{Value: denial.Detail()}
}
