package containment

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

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
		return now.Sub(at) >= ceiling.CrashWindow
	})
	r.crashedAt = append(r.crashedAt, now)
	if len(r.crashedAt) >= ceiling.CrashLimit {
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
