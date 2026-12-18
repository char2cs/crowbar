package contract

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func importFailure(
	err error,
) (
	wired wit.Error,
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
	return wit.ErrorFailed{Value: err.Error()}
}

func denialFailure(
	err error,
) (
	wired wit.Error,
	matched bool,
) {
	var refused model.Refused
	if errors.As(err, &refused) {
		return wit.ErrorDenied{Value: wit.DenialRefused{Value: refused.Reason}}, true
	}
	var needs model.NeedsApproval
	if errors.As(err, &needs) {
		return wit.ErrorDenied{Value: wit.DenialNeedsApproval{Value: needs.Grant}}, true
	}
	return nil, false
}

func reasonFailure(
	err error,
) (
	wired wit.Error,
	matched bool,
) {
	var unavailable model.Unavailable
	if errors.As(err, &unavailable) {
		return wit.ErrorUnavailable{Value: unavailable.Reason}, true
	}
	var invalid model.Invalid
	if errors.As(err, &invalid) {
		return wit.ErrorInvalid{Value: invalid.Reason}, true
	}
	var missing model.NotFound
	if errors.As(err, &missing) {
		return wit.ErrorNotFound{Value: missing.What}, true
	}
	var failed model.Failed
	if errors.As(err, &failed) {
		return wit.ErrorFailed{Value: failed.Reason}, true
	}
	return nil, false
}

func plainFailure(
	err error,
) (
	wired wit.Error,
	matched bool,
) {
	var conflict model.Conflict
	switch {
	case errors.As(err, &conflict):
		return wit.ErrorConflict{Value: conflict.Revision}, true
	case errors.Is(err, model.ErrTimeout):
		return wit.ErrorTimeout{}, true
	case errors.Is(err, model.ErrCancelled):
		return wit.ErrorCancelled{}, true
	case errors.Is(err, model.ErrFull):
		return wit.ErrorFull{}, true
	}
	return nil, false
}
