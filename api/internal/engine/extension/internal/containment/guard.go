package containment

import (
	"context"
	"errors"
	"fmt"

	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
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
	call crashCall,
) bool {
	var trap *wasmcrash.Error
	if !errors.As(err, &trap) {
		return false
	}
	pulledTimeout := call == callPulled && budget.Expired(err)
	return !pulledTimeout
}

func spared(
	err error,
) bool {
	var missing verdict.Unapproved
	var off verdict.Off
	return errors.As(err, &missing) || errors.As(err, &off)
}

func typedCause(
	err error,
) error {
	var unapproved verdict.Unapproved
	if errors.As(err, &unapproved) {
		return unapproved
	}
	var off verdict.Off
	if errors.As(err, &off) {
		return off
	}
	if budget.Expired(err) {
		return budget.ErrWallClock
	}
	return nil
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
