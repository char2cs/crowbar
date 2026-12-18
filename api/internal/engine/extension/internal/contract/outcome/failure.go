package outcome

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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
	var refused verdict.Refused
	if errors.As(err, &refused) {
		return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: refused.Reason}}, true
	}
	var needs verdict.NeedsApproval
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
	var unavailable fault.Unavailable
	if errors.As(err, &unavailable) {
		return runtime.ErrorUnavailable{Value: unavailable.Reason}, true
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		return runtime.ErrorInvalid{Value: invalid.Reason}, true
	}
	var missing fault.NotFound
	if errors.As(err, &missing) {
		return runtime.ErrorNotFound{Value: missing.What}, true
	}
	var failed fault.Failed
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
	var conflict fault.Conflict
	switch {
	case errors.As(err, &conflict):
		return runtime.ErrorConflict{Value: conflict.Revision}, true
	case errors.Is(err, ceiling.ErrTimeout):
		return runtime.ErrorTimeout{}, true
	case errors.Is(err, fault.ErrCancelled):
		return runtime.ErrorCancelled{}, true
	case errors.Is(err, ceiling.ErrFull):
		return runtime.ErrorFull{}, true
	}
	return nil, false
}
