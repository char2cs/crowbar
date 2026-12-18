package containment

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Containment struct {
	now       func() time.Time
	mu        sync.Mutex
	records   map[domain.ExtensionID]*crashRecord
	latencies map[domain.ExtensionID]*latencyRing
}

func New(
	now func() time.Time,
) *Containment {
	return &Containment{
		now:       now,
		records:   map[domain.ExtensionID]*crashRecord{},
		latencies: map[domain.ExtensionID]*latencyRing{},
	}
}

func (c *Containment) Run(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, id, callStandard, invoke)
}

func (c *Containment) RunPulled(
	ctx context.Context,
	id domain.ExtensionID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return c.run(ctx, id, callPulled, invoke)
}

func (c *Containment) Restart(
	id domain.ExtensionID,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordLocked(id).restart(c.now())
}

func (c *Containment) Status(
	id domain.ExtensionID,
) CrashStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	return CrashStatus{
		State:    rec.state(c.now()),
		RetryAt:  rec.retryAt,
		Counters: rec.counters,
	}
}

func (c *Containment) run(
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

func (c *Containment) recordLocked(
	id domain.ExtensionID,
) *crashRecord {
	rec, found := c.records[id]
	if !found {
		rec = &crashRecord{}
		c.records[id] = rec
	}
	return rec
}

func (c *Containment) admit(
	id domain.ExtensionID,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	rec := c.recordLocked(id)
	state := rec.state(c.now())
	if state == CrashStateCrashed {
		return fault.Unavailable{Reason: string(id) + " crashed"}
	}
	if state == CrashStateBackoff {
		return fault.Unavailable{Reason: string(id) + " is restarting"}
	}
	rec.counters.Calls++
	return nil
}

func (c *Containment) settle(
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
	if limit := limitHit(result.err); limit != CrashLimitNone {
		rec.counters.LastLimit = limit
	}
	if isTimeout(result.err) {
		rec.counters.Timeouts++
	}
	if !isCrash(result.err, call) {
		return nil, result.err
	}
	rec.crash(c.now())
	return nil, fault.Failed{Reason: result.err.Error()}
}
