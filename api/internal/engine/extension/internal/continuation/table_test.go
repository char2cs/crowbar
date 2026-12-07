package continuation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
)

const (
	git      = domain.ExtensionID("git")
	other    = domain.ExtensionID("other")
	topic    = "worktree-a"
	timeout  = 50 * time.Second
	fallback = "no new comments"
)

type fakeClock struct {
	now   time.Time
	armed chan time.Duration
	fired chan time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{
		now:   time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		armed: make(chan time.Duration, 16),
		fired: make(chan time.Time, 1),
	}
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) After(
	d time.Duration,
) <-chan time.Time {
	c.armed <- d
	return c.fired
}

type awaited struct {
	value []byte
	err   error
}

func startAwait(
	ctx context.Context,
	table *continuation.Table,
	id string,
	limit time.Duration,
	clock *fakeClock,
) (
	out <-chan awaited,
	armed time.Duration,
) {
	results := make(chan awaited, 1)
	go func() {
		value, err := table.Await(ctx, id, limit)
		results <- awaited{value: value, err: err}
	}()
	return results, <-clock.armed
}

func TestNewStartsWithNoWaits(t *testing.T) {
	table := continuation.New(newFakeClock())
	require.Empty(t, table.List(git, topic))
}
