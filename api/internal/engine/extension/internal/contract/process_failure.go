package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func brokerFailed[O any](
	err error,
) (
	result wit.Result[O, wit.Error],
) {
	return wit.Result[O, wit.Error]{Err: wireImportError(err), Failed: true}
}

func wireImportError(
	err error,
) (
	wired wit.Error,
) {
	wired, typed := wireTyped(err)
	if typed {
		return wired
	}
	switch {
	case errors.Is(err, model.ErrCancelled), errors.Is(err, context.Canceled):
		return wit.ErrorCancelled{}
	case errors.Is(err, model.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return wit.ErrorTimeout{}
	case errors.Is(err, model.ErrFull):
		return wit.ErrorFull{}
	}
	return wireCoded(err)
}

func wireTyped(
	err error,
) (
	wired wit.Error,
	typed bool,
) {
	var denied model.Denied
	var invalid model.Invalid
	var unavailable model.Unavailable
	var notFound model.NotFound
	var failure model.Failed
	switch {
	case errors.As(err, &denied):
		return wit.ErrorDenied{Value: wireDenial(denied.Denial)}, true
	case errors.As(err, &invalid):
		return wit.ErrorInvalid{Value: invalid.Reason}, true
	case errors.As(err, &unavailable):
		return wit.ErrorUnavailable{Value: unavailable.Reason}, true
	case errors.As(err, &notFound):
		return wit.ErrorNotFound{Value: notFound.What}, true
	case errors.As(err, &failure):
		return wit.ErrorFailed{Value: failure.Reason}, true
	}
	return nil, false
}

func wireCoded(
	err error,
) (
	wired wit.Error,
) {
	code := problem.CodeOf(err)
	if code == problem.Forbidden {
		return wit.ErrorDenied{Value: wit.DenialRefused{Value: err.Error()}}
	}
	if code == problem.InvalidArgument || code == problem.TooLarge {
		return wit.ErrorInvalid{Value: err.Error()}
	}
	if code == problem.NotFound {
		return wit.ErrorNotFound{Value: err.Error()}
	}
	if code == problem.Unavailable {
		return wit.ErrorUnavailable{Value: err.Error()}
	}
	return wit.ErrorFailed{Value: err.Error()}
}

func wireDenial(
	denial model.Denial,
) (
	wired wit.Denial,
) {
	switch value := denial.(type) {
	case model.NeedsApproval:
		return wit.DenialNeedsApproval{Value: value.Grant}
	case model.Refused:
		return wit.DenialRefused{Value: value.Reason}
	}
	return wit.DenialRefused{Value: denial.Error()}
}
