package containment

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type monitor struct {
	now       func() time.Time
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
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordLocked(id).Failing.Restart(c.now())
}

func (c *monitor) Status(
	id extension.ID,
) crash.Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	return rec.Reading.Status(c.now())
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
	return c.settle(id, call, outcome)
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
	state := rec.Reading.State(c.now())
	if state == crash.StateCrashed {
		return fault.Unavailable{Reason: string(id) + " crashed"}
	}
	if state == crash.StateBackoff {
		return fault.Unavailable{Reason: string(id) + " is restarting"}
	}
	rec.Counting.Called()
	return nil
}

func (c *monitor) settle(
	id extension.ID,
	call crashCall,
	result crashOutcome,
) (
	results []any,
	err error,
) {
	if result.err == nil {
		return result.results, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	if limit := limitHit(result.err); limit != crash.LimitNone {
		rec.Counting.Limited(limit)
	}
	if isTimeout(result.err) {
		rec.Counting.TimedOut()
	}
	if !isCrash(result.err, call) {
		return nil, result.err
	}
	rec.Failing.Crash(c.now())
	return nil, fault.Failed{Reason: result.err.Error()}
}

func New(
	now func() time.Time,
) (
	containment Containment,
) {
	opened := &monitor{
		now:       now,
		records:   map[extension.ID]crash.Record{},
		latencies: map[extension.ID]*latencyRing{},
	}
	return Containment{Runner: opened, Status: opened}
}
