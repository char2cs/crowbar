package containment

import (
	"context"
	"errors"
	"fmt"

	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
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

func isCrash(
	err error,
	kind crashCall,
) bool {
	var trap *wasmcrash.Error
	if !errors.As(err, &trap) {
		return false
	}
	pulledTimeout := kind == callPulled && budget.Expired(err)
	return !pulledTimeout
}

func spared(
	ctx context.Context,
	err error,
) bool {
	if callerLeft(ctx, err) || errors.Is(err, instance.ErrJoined) {
		return true
	}
	var missing verdict.Unapproved
	var off verdict.Off
	return errors.As(err, &missing) || errors.As(err, &off)
}

func callerLeft(
	ctx context.Context,
	err error,
) bool {
	if limitHit(err) != crash.LimitNone {
		return false
	}
	return ctx.Err() != nil && errors.Is(err, context.Canceled)
}

func told(
	cause error,
) string {
	var trap *wasmcrash.Error
	if !errors.As(cause, &trap) {
		return cause.Error()
	}
	return trap.Summary()
}

func kindOf(
	cause error,
) string {
	var trap *wasmcrash.Error
	if !errors.As(cause, &trap) {
		return cause.Error()
	}
	return trap.Kind()
}

func limitHit(
	err error,
) crash.Limit {
	switch {
	case errors.Is(err, budget.ErrCPUBudget):
		return crash.LimitCPU
	case budget.Expired(err):
		return crash.LimitWallClock
	default:
		return crash.LimitNone
	}
}
