package outcome

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func BrokerFailed[O any](
	err error,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Err: wireImportError(err), Failed: true}
}

func wireImportError(
	err error,
) (
	wired runtime.Error,
) {
	wired, typed := wireTyped(err)
	if typed {
		return wired
	}
	switch {
	case errors.Is(err, fault.ErrCancelled), errors.Is(err, context.Canceled):
		return runtime.ErrorCancelled{}
	case errors.Is(err, ceiling.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return runtime.ErrorTimeout{}
	case errors.Is(err, ceiling.ErrFull):
		return runtime.ErrorFull{}
	}
	return wireCoded(err)
}

func wireTyped(
	err error,
) (
	wired runtime.Error,
	typed bool,
) {
	var denied verdict.Denied
	var invalid fault.Invalid
	var unavailable fault.Unavailable
	var notFound fault.NotFound
	var failure fault.Failed
	switch {
	case errors.As(err, &denied):
		return runtime.ErrorDenied{Value: wireDenial(denied.Denial)}, true
	case errors.As(err, &invalid):
		return runtime.ErrorInvalid{Value: invalid.Reason}, true
	case errors.As(err, &unavailable):
		return runtime.ErrorUnavailable{Value: unavailable.Reason}, true
	case errors.As(err, &notFound):
		return runtime.ErrorNotFound{Value: notFound.What}, true
	case errors.As(err, &failure):
		return runtime.ErrorFailed{Value: failure.Reason}, true
	}
	return nil, false
}

func wireCoded(
	err error,
) (
	wired runtime.Error,
) {
	code := problem.CodeOf(err)
	if code == problem.Forbidden {
		return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: err.Error()}}
	}
	if code == problem.InvalidArgument || code == problem.TooLarge {
		return runtime.ErrorInvalid{Value: err.Error()}
	}
	if code == problem.NotFound {
		return runtime.ErrorNotFound{Value: err.Error()}
	}
	if code == problem.Unavailable {
		return runtime.ErrorUnavailable{Value: err.Error()}
	}
	return runtime.ErrorFailed{Value: err.Error()}
}

func wireDenial(
	denial verdict.Denial,
) (
	wired runtime.Denial,
) {
	switch value := denial.(type) {
	case verdict.NeedsApproval:
		return runtime.DenialNeedsApproval{Value: value.Grant}
	case verdict.Refused:
		return runtime.DenialRefused{Value: value.Reason}
	}
	return runtime.DenialRefused{Value: denial.Error()}
}
