package containment

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
			done <- crashOutcome{err: &runtime.CrashError{Action: panicAction, Cause: cause}}
		}
	}()
	results, err := invoke(ctx)
	done <- crashOutcome{results: results, err: err}
}

func isTimeout(
	err error,
) bool {
	return errors.Is(err, runtime.ErrWallClock) || errors.Is(err, context.DeadlineExceeded)
}

func isCrash(
	err error,
	call crashCall,
) bool {
	var trap *runtime.CrashError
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
	case errors.Is(err, runtime.ErrCPUBudget):
		return CrashLimitCPU
	case isTimeout(err):
		return CrashLimitWallClock
	default:
		return CrashLimitNone
	}
}

func backoffFor(
	crashes int,
) time.Duration {
	if crashes <= 1 {
		return model.CrashBackoffFirst
	}
	return model.CrashBackoffSecond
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

type crashRecord struct {
	crashedAt []time.Time
	crashed   bool
	retryAt   time.Time
	counters  CrashCounters
}

func (r *crashRecord) state(
	now time.Time,
) CrashState {
	if r.crashed {
		return CrashStateCrashed
	}
	if now.Before(r.retryAt) {
		return CrashStateBackoff
	}
	return CrashStateHealthy
}

func (r *crashRecord) crash(
	now time.Time,
) {
	r.counters.Crashes++
	r.crashedAt = slices.DeleteFunc(r.crashedAt, func(at time.Time) bool {
		return now.Sub(at) >= model.CrashWindow
	})
	r.crashedAt = append(r.crashedAt, now)
	if len(r.crashedAt) >= model.CrashLimit {
		r.crashed = true
		return
	}
	r.retryAt = now.Add(backoffFor(len(r.crashedAt)))
}

func (r *crashRecord) restart(
	now time.Time,
) {
	r.crashed = false
	r.retryAt = now
	r.crashedAt = nil
}
