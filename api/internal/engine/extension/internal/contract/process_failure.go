package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func brokerFailed[O any](
	err error,
) (
	result witabi.Result[O, wittypes.Error],
) {
	return witabi.Result[O, wittypes.Error]{Err: wireImportError(err), Failed: true}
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
	case errors.Is(err, model.ErrCancelled), errors.Is(err, context.Canceled):
		return wittypes.ErrorCancelled{}
	case errors.Is(err, model.ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return wittypes.ErrorTimeout{}
	case errors.Is(err, model.ErrFull):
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
	var denied model.Denied
	var invalid model.Invalid
	var unavailable model.Unavailable
	var notFound model.NotFound
	var failure model.Failed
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
	denial model.Denial,
) (
	wired wittypes.Denial,
) {
	switch value := denial.(type) {
	case model.NeedsApproval:
		return wittypes.DenialNeedsApproval{Value: value.Grant}
	case model.Refused:
		return wittypes.DenialRefused{Value: value.Reason}
	}
	return wittypes.DenialRefused{Value: denial.Error()}
}
