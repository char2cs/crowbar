package containment

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment/internal/tally"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type monitor struct {
	now       func() time.Time
	changed   func(id extension.ID, state crash.State)
	trapped   func(ctx context.Context, id extension.ID)
	mu        sync.Mutex
	records   map[extension.ID]crash.Record
	tries     map[extension.ID]tally.Tally
	latencies map[extension.ID]*latencyRing
}

func (c *monitor) Run(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, asked{id: id, kind: callStandard}, invoke)
}

func (c *monitor) RunPulled(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, asked{id: id, kind: callPulled}, invoke)
}

func (c *monitor) Job(
	name string,
) (
	run func(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) ([]any, error),
) {
	return func(
		ctx context.Context,
		id extension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		results []any,
		err error,
	) {
		return c.run(ctx, asked{id: id, kind: callJob, job: name}, invoke)
	}
}

func (c *monitor) Restart(
	id extension.ID,
) {
	c.forget(id)
	c.changed(id, crash.StateHealthy)
}

func (c *monitor) forget(
	id extension.ID,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordLocked(id).Restart()
	delete(c.tries, id)
}

func (c *monitor) Tried(
	id extension.ID,
	job string,
	reason string,
) (
	dropped bool,
) {
	if !c.tried(id, job, reason) {
		return false
	}
	c.changed(id, c.Status(id).State)
	return true
}

func (c *monitor) tried(
	id extension.ID,
	job string,
	reason string,
) (
	dropped bool,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tallyLocked(id).Add(job, reason)
}

func (c *monitor) Forget(
	id extension.ID,
	job string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tallyLocked(id).Forget(job)
}

func (c *monitor) Denied(
	id extension.ID,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordLocked(id).Denied()
}

func (c *monitor) Status(
	id extension.ID,
) (
	status crash.Status,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	status = c.recordLocked(id).Status()
	maps.Copy(status.Stopped, c.tallyLocked(id).Reasons())
	return status
}

func (c *monitor) Stopped(
	id extension.ID,
	job string,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, dropped := c.tallyLocked(id).Reasons()[job]
	return c.recordLocked(id).Stopped(job) || dropped
}

func (c *monitor) tallyLocked(
	id extension.ID,
) tally.Tally {
	held, found := c.tries[id]
	if !found {
		held = tally.New()
		c.tries[id] = held
	}
	return held
}

func (c *monitor) run(
	ctx context.Context,
	call asked,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	if err := c.admit(call.id); err != nil {
		return nil, err
	}
	started := c.now()
	done := make(chan crashOutcome, 1)
	go guarded(ctx, invoke, done)
	outcome := <-done
	c.observe(call.id, c.now().Sub(started))
	return c.settle(ctx, call, outcome)
}

func (c *monitor) recordLocked(
	id extension.ID,
) crash.Record {
	rec, found := c.records[id]
	if !found {
		rec = crash.NewRecord()
		c.records[id] = rec
	}
	return rec
}

func (c *monitor) admit(
	id extension.ID,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	if rec.Status().State == crash.StateCrashed {
		return fault.Unavailable{Reason: string(id) + " crashed"}
	}
	rec.Called()
	return nil
}

func (c *monitor) settle(
	ctx context.Context,
	call asked,
	result crashOutcome,
) (
	results []any,
	err error,
) {
	if result.err == nil {
		c.succeeded(call)
		return result.results, nil
	}
	stopped, crashedNow, err := c.failed(ctx, call, result.err)
	if ended := ending.Run(ctx, err); ended != nil {
		err = errors.Join(err, ended)
	}
	if stopped {
		c.changed(call.id, c.Status(call.id).State)
	}
	if crashedNow {
		c.trapped(ctx, call.id)
	}
	return nil, err
}

func (c *monitor) succeeded(
	call asked,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(call.id)
	rec.Started()
	rec.JobDone(call.job)
}

func (c *monitor) failed(
	ctx context.Context,
	call asked,
	cause error,
) (
	stopped bool,
	crashedNow bool,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(call.id)
	noteLimits(rec, cause)
	if errors.Is(cause, instance.ErrStart) {
		return !spared(ctx, cause) && rec.StartFailed(told(cause)), false, cause
	}
	rec.Started()
	if !isCrash(cause, call.kind) {
		return false, false, cause
	}
	failure := fault.Failed{Reason: told(cause), Cause: cause}
	if spared(ctx, cause) {
		return false, false, failure
	}
	rec.Crashed()
	return call.kind == callJob && rec.JobFailed(call.job, kindOf(cause)), true, failure
}

func noteLimits(
	rec crash.Record,
	cause error,
) {
	if limit := limitHit(cause); limit != crash.LimitNone {
		rec.Limited(limit)
	}
	if budget.Expired(cause) {
		rec.TimedOut()
	}
}

func New(
	now func() time.Time,
	changed func(id extension.ID, state crash.State),
	trapped func(ctx context.Context, id extension.ID),
) (
	containment Containment,
) {
	opened := &monitor{
		now:       now,
		changed:   changed,
		trapped:   trapped,
		records:   map[extension.ID]crash.Record{},
		tries:     map[extension.ID]tally.Tally{},
		latencies: map[extension.ID]*latencyRing{},
	}
	return Containment{Runner: opened, Status: opened, Tries: opened}
}
