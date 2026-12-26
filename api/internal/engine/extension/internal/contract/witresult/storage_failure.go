package witresult

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func importFailure(
	err error,
) (
	wired wittypes.Error,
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
	return wittypes.ErrorFailed{Value: err.Error()}
}

func denialFailure(
	err error,
) (
	wired wittypes.Error,
	matched bool,
) {
	var denial verdict.Denial
	if !errors.As(err, &denial) {
		return nil, false
	}
	return wittypes.ErrorDenied{Value: wireDenial(denial)}, true
}

func reasonFailure(
	err error,
) (
	wired wittypes.Error,
	matched bool,
) {
	var unavailable fault.Unavailable
	if errors.As(err, &unavailable) {
		return wittypes.ErrorUnavailable{Value: unavailable.Reason}, true
	}
	var invalid fault.Invalid
	if errors.As(err, &invalid) {
		return wittypes.ErrorInvalid{Value: invalid.Reason}, true
	}
	var missing fault.NotFound
	if errors.As(err, &missing) {
		return wittypes.ErrorNotFound{Value: missing.What}, true
	}
	var failed fault.Failed
	if errors.As(err, &failed) {
		return wittypes.ErrorFailed{Value: failed.Reason}, true
	}
	return nil, false
}

func plainFailure(
	err error,
) (
	wired wittypes.Error,
	matched bool,
) {
	var conflict storageop.Conflict
	switch {
	case errors.As(err, &conflict):
		return wittypes.ErrorConflict{Value: conflict.Revision}, true
	case errors.Is(err, fault.ErrTimeout):
		return wittypes.ErrorTimeout{}, true
	case errors.Is(err, fault.ErrCancelled):
		return wittypes.ErrorCancelled{}, true
	case errors.Is(err, ceiling.ErrFull):
		return wittypes.ErrorFull{}, true
	}
	return nil, false
}
