package deadline

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type counting struct {
	deps      Deps
	mu        sync.Mutex
	working   map[string]bool
	stretches map[string]*stretch
}

func New(
	deps Deps,
) Limit {
	return &counting{deps: deps, working: map[string]bool{}, stretches: map[string]*stretch{}}
}

func (c *counting) Arm(
	ctx context.Context,
	threadID string,
	limit time.Duration,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.drop(threadID)
	if _, err := c.deps.Records.Apply(ctx, command.SetTimeLimit{ThreadID: threadID, Limit: limit}); err != nil {
		return fmt.Errorf("deadline: arm %s: %w", threadID, err)
	}
	if c.working[threadID] {
		c.count(ctx, threadID)
	}
	return nil
}

func (c *counting) Hold(
	ctx context.Context,
	threadID string,
	verdict quiet.Verdict,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.working[threadID] = verdict.Working()
	switch {
	case verdict.Working():
		c.count(ctx, threadID)
	case verdict.Quiet():
		c.end(ctx, threadID)
	default:
		c.pause(ctx, threadID)
	}
}

func (c *counting) end(
	ctx context.Context,
	threadID string,
) {
	c.drop(threadID)
	found, err := c.deps.Records.Get(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "deadline: end the limit", "thread_id", threadID, "err", err)
		return
	}
	if found.TimeLimit != 0 {
		c.keep(ctx, command.SetTimeLimit{ThreadID: threadID})
	}
}

func (c *counting) count(
	ctx context.Context,
	threadID string,
) {
	if c.stretches[threadID] != nil {
		return
	}
	found, err := c.deps.Records.Get(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "deadline: read the limit", "thread_id", threadID, "err", err)
		return
	}
	if found.TimeLimit == 0 {
		return
	}
	running := &stretch{since: c.deps.Now()}
	running.stop = c.deps.After(found.TimeLimit-found.Worked, func() {
		c.expire(context.WithoutCancel(ctx), threadID, running)
	})
	c.stretches[threadID] = running
}

func (c *counting) pause(
	ctx context.Context,
	threadID string,
) {
	running := c.drop(threadID)
	if running == nil {
		return
	}
	found, err := c.deps.Records.Get(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "deadline: keep the time worked", "thread_id", threadID, "err", err)
		return
	}
	worked := found.Worked + c.deps.Now().Sub(running.since)
	c.keep(ctx, command.SetTimeLimit{ThreadID: threadID, Limit: found.TimeLimit, Worked: worked})
}

func (c *counting) drop(
	threadID string,
) *stretch {
	running := c.stretches[threadID]
	if running != nil {
		running.stop()
		delete(c.stretches, threadID)
	}
	return running
}

func (c *counting) keep(
	ctx context.Context,
	limit command.SetTimeLimit,
) {
	if _, err := c.deps.Records.Apply(ctx, limit); err != nil {
		slog.WarnContext(ctx, "deadline: keep the time worked", "thread_id", limit.ThreadID, "err", err)
	}
}

func (c *counting) expire(
	ctx context.Context,
	threadID string,
	running *stretch,
) {
	if !c.claim(ctx, threadID, running) {
		return
	}
	c.deps.Expire(ctx, threadID)
}

func (c *counting) claim(
	ctx context.Context,
	threadID string,
	running *stretch,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stretches[threadID] != running {
		return false
	}
	delete(c.stretches, threadID)
	c.keep(ctx, command.SetTimeLimit{ThreadID: threadID})
	return true
}
