package containment

import (
	"context"
	"errors"
	"fmt"

	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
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
			done <- crashOutcome{err: &wasmcrash.Error{Action: panicAction, Cause: cause}}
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
	var trap *wasmcrash.Error
	if !errors.As(err, &trap) {
		return false
	}
	pulledTimeout := call == callPulled && isTimeout(err)
	return !pulledTimeout
}

func limitHit(
	err error,
) crash.Limit {
	switch {
	case errors.Is(err, budget.ErrCPUBudget):
		return crash.LimitCPU
	case isTimeout(err):
		return crash.LimitWallClock
	default:
		return crash.LimitNone
	}
}

type crashCall int

const (
	callStandard crashCall = iota
	callPulled
)

type crashOutcome struct {
	results []any
	err     error
}
