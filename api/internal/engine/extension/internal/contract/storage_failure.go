package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func importFailure(
	err error,
) (
	wired runtime.Error,
) {
	if wired, matched := denialFailure(err); matched {
		return wired
	}
	if wired, matched := reasonFailure(err); matched {
		return wired
	}
	if wired, matched := plainFailure(err); matched {
		return wired
	}
	return runtime.ErrorFailed{Value: err.Error()}
}

func denialFailure(
	err error,
) (
	wired runtime.Error,
	matched bool,
) {
	var refused model.Refused
	if errors.As(err, &refused) {
		return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: refused.Reason}}, true
	}
	var needs model.NeedsApproval
	if errors.As(err, &needs) {
		return runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: needs.Grant}}, true
	}
	return nil, false
}

func reasonFailure(
	err error,
) (
	wired runtime.Error,
	matched bool,
) {
	var unavailable model.Unavailable
	if errors.As(err, &unavailable) {
		return runtime.ErrorUnavailable{Value: unavailable.Reason}, true
	}
	var invalid model.Invalid
	if errors.As(err, &invalid) {
		return runtime.ErrorInvalid{Value: invalid.Reason}, true
	}
	var missing model.NotFound
	if errors.As(err, &missing) {
		return runtime.ErrorNotFound{Value: missing.What}, true
	}
	var failed model.Failed
	if errors.As(err, &failed) {
		return runtime.ErrorFailed{Value: failed.Reason}, true
	}
	return nil, false
}

func plainFailure(
	err error,
) (
	wired runtime.Error,
	matched bool,
) {
	var conflict model.Conflict
	switch {
	case errors.As(err, &conflict):
		return runtime.ErrorConflict{Value: conflict.Revision}, true
	case errors.Is(err, model.ErrTimeout):
		return runtime.ErrorTimeout{}, true
	case errors.Is(err, model.ErrCancelled):
		return runtime.ErrorCancelled{}, true
	case errors.Is(err, model.ErrFull):
		return runtime.ErrorFull{}, true
	}
	return nil, false
}
