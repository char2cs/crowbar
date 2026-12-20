package continuation_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/stretchr/testify/require"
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
	table continuation.Table,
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

func TestDisableAnswersOnlyThatExtensionsWaitsWithItsName(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	gitWait := table.Pending(git, timeout, nil, topic)
	otherWait := table.Pending(other, timeout, nil, topic)
	table.Disable(git, "Git")
	_, err := table.Await(context.Background(), gitWait, timeout)
	require.ErrorIs(t, err, continuation.ErrOff)
	require.EqualError(t, err, "Git is off")
	require.Equal(t, []string{otherWait}, table.List(other, topic))
}

func TestShutdownEndsEveryParkedCallWithARetryableError(t *testing.T) {
	table := continuation.New(newFakeClock())
	ids := []string{table.Pending(git, timeout, nil, topic), table.Pending(other, timeout, nil, topic)}
	table.Shutdown()
	for _, id := range ids {
		_, err := table.Await(context.Background(), id, timeout)
		require.ErrorIs(t, err, model.ErrUnavailable)
	}
}

func TestOffNamesTheExtensionAndMatchesTheSentinel(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "git", in: "Git", want: "Git is off"},
		{name: "other", in: "Notes", want: "Notes is off"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := error(continuation.Off{Extension: tc.in})
			require.Equal(t, tc.want, err.Error())
			require.ErrorIs(t, err, continuation.ErrOff)
		})
	}
}
