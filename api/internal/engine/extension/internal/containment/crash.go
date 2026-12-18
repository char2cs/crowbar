package containment

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

const (
	panicReason = "panic: %v"
	panicAction = "call"
)

func guarded(
	ctx context.Context,
	invoke func(ctx context.Context) ([]any, error),
	done chan<- crashOutcome,
) {
	defer func() {
		if value := recover(); value != nil {
			cause := fmt.Errorf(panicReason, value)
			done <- crashOutcome{err: &crash.Error{Action: panicAction, Cause: cause}}
		}
	}()
	results, err := invoke(ctx)
	done <- crashOutcome{results: results, err: err}
}

func isTimeout(
	err error,
) bool {
	return errors.Is(err, budget.ErrWallClock) || errors.Is(err, context.DeadlineExceeded)
}

func isCrash(
	err error,
	call crashCall,
) bool {
	var trap *crash.Error
	if !errors.As(err, &trap) {
		return false
	}
	pulledTimeout := call == callPulled && isTimeout(err)
	return !pulledTimeout
}

func limitHit(
	err error,
) CrashLimit {
	switch {
	case errors.Is(err, budget.ErrCPUBudget):
		return CrashLimitCPU
	case isTimeout(err):
		return CrashLimitWallClock
	default:
		return CrashLimitNone
	}
}
