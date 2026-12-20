package containment

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type monitor struct {
	now       func() time.Time
	mu        sync.Mutex
	records   map[domain.ExtensionID]*crash.Record
	latencies map[domain.ExtensionID]*latencyRing
}

func (c *monitor) Run(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, id, callStandard, invoke)
}

func (c *monitor) RunPulled(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, id, callPulled, invoke)
}

func (c *monitor) Restart(
	id domain.ExtensionID,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordLocked(id).Restart(c.now())
}

func (c *monitor) Status(
	id domain.ExtensionID,
) crash.Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	return rec.Status(c.now())
}

func (c *monitor) run(
	ctx context.Context,
	id domain.ExtensionID,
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
	id domain.ExtensionID,
) *crash.Record {
	rec, found := c.records[id]
	if !found {
		rec = &crash.Record{}
		c.records[id] = rec
	}
	return rec
}

func (c *monitor) admit(
	id domain.ExtensionID,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	state := rec.State(c.now())
	if state == crash.StateCrashed {
		return model.Unavailable{Reason: string(id) + " crashed"}
	}
	if state == crash.StateBackoff {
		return model.Unavailable{Reason: string(id) + " is restarting"}
	}
	rec.Called()
	return nil
}

func (c *monitor) settle(
	id domain.ExtensionID,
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
		rec.Limited(limit)
	}
	if isTimeout(result.err) {
		rec.TimedOut()
	}
	if !isCrash(result.err, call) {
		return nil, result.err
	}
	rec.Crash(c.now())
	return nil, model.Failed{Reason: result.err.Error()}
}
