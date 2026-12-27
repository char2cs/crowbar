package containment

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type monitor struct {
	now       func() time.Time
	changed   func(id extension.ID, state crash.State)
	mu        sync.Mutex
	records   map[extension.ID]crash.Record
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
	return c.run(ctx, id, callStandard, invoke)
}

func (c *monitor) RunPulled(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, id, callPulled, invoke)
}

func (c *monitor) Restart(
	id extension.ID,
) {
	c.changed(id, c.restarted(id))
}

func (c *monitor) restarted(
	id extension.ID,
) (
	state crash.State,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	rec.Restart(c.now())
	return rec.State(c.now())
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
) crash.Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	return rec.Status(c.now())
}

func (c *monitor) run(
	ctx context.Context,
	id extension.ID,
	call crashCall,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	if err := c.admit(id); err != nil {
		return nil, err
	}
	started := c.now()
	done := make(chan crashOutcome, 1)
	go guarded(ctx, invoke, done)
	outcome := <-done
	c.observe(id, c.now().Sub(started))
	return c.settle(ctx, id, call, outcome)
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
	state := rec.State(c.now())
	if state == crash.StateCrashed {
		return fault.Unavailable{Reason: string(id) + " crashed"}
	}
	if state == crash.StateBackoff {
		return fault.Unavailable{Reason: string(id) + " is restarting"}
	}
	rec.Called()
	return nil
}

func (c *monitor) settle(
	ctx context.Context,
	id extension.ID,
	call crashCall,
	result crashOutcome,
) (
	results []any,
	err error,
) {
	if result.err == nil {
		c.succeeded(id)
		return result.results, nil
	}
	state, moved, err := c.failed(ctx, id, call, result.err)
	if ended := ending.Run(ctx, err); ended != nil {
		err = errors.Join(err, ended)
	}
	if moved {
		c.changed(id, state)
	}
	return nil, err
}

func (c *monitor) succeeded(
	id extension.ID,
) {
	if c.recovered(id) {
		c.changed(id, crash.StateHealthy)
	}
}

func (c *monitor) recovered(
	id extension.ID,
) (
	recovered bool,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.recordLocked(id).Succeeded(c.now())
}

func (c *monitor) failed(
	ctx context.Context,
	id extension.ID,
	call crashCall,
	cause error,
) (
	state crash.State,
	moved bool,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	if limit := limitHit(cause); limit != crash.LimitNone {
		rec.Limited(limit)
	}
	if budget.Expired(cause) {
		rec.TimedOut()
	}
	if !isCrash(cause, call) {
		return "", false, cause
	}
	failure := fault.Failed{Reason: told(cause), Cause: cause}
	if spared(ctx, cause) {
		return "", false, failure
	}
	now := c.now()
	before := rec.State(now)
	rec.Crash(now, told(cause))
	state = rec.State(now)
	return state, state != before, failure
}

func New(
	now func() time.Time,
	changed func(id extension.ID, state crash.State),
) (
	containment Containment,
) {
	opened := &monitor{
		now:       now,
		changed:   changed,
		records:   map[extension.ID]crash.Record{},
		latencies: map[extension.ID]*latencyRing{},
	}
	return Containment{Runner: opened, Status: opened}
}
