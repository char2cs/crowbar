package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func succeeded[O any](
	value O,
) (
	result runtime.Result[O, runtime.Error],
) {
	return runtime.Result[O, runtime.Error]{Ok: value}
}

func failed[O any](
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
	case errors.Is(err, model.ErrCancelled), errors.Is(err, context.Canceled):
		return runtime.ErrorCancelled{}
	case errors.Is(err, model.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return runtime.ErrorTimeout{}
	case errors.Is(err, model.ErrFull):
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
	var denied model.Denied
	var invalid model.Invalid
	var unavailable model.Unavailable
	var notFound model.NotFound
	var failure model.Failed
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
	denial model.Denial,
) (
	wired runtime.Denial,
) {
	switch value := denial.(type) {
	case model.NeedsApproval:
		return runtime.DenialNeedsApproval{Value: value.Grant}
	case model.Refused:
		return runtime.DenialRefused{Value: value.Reason}
	}
	return runtime.DenialRefused{Value: denial.Error()}
}
