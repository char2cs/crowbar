package crash

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

type crashLog struct {
	crashedAt []time.Time
	crashed   bool
	retryAt   time.Time
	counters  Counters
}

func (r *crashLog) State(
	now time.Time,
) State {
	if r.crashed {
		return StateCrashed
	}
	if now.Before(r.retryAt) {
		return StateBackoff
	}
	return StateHealthy
}

func (r *crashLog) Status(
	now time.Time,
) Status {
	return Status{State: r.State(now), RetryAt: r.retryAt, Counters: r.counters}
}

func (r *crashLog) Called() {
	r.counters.Calls++
}

func (r *crashLog) TimedOut() {
	r.counters.Timeouts++
}

func (r *crashLog) Limited(
	limit Limit,
) {
	r.counters.LastLimit = limit
}

func (r *crashLog) Crash(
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

func (r *crashLog) Restart(
	now time.Time,
) {
	r.crashed = false
	r.retryAt = now
	r.crashedAt = nil
}

func backoffFor(
	crashes int,
) time.Duration {
	if crashes <= 1 {
		return ceiling.CrashBackoffFirst
	}
	return ceiling.CrashBackoffSecond
}

func NewRecord() Record {
	held := &crashLog{}
	return Record{Counting: held, Failing: held, Reading: held}
}
