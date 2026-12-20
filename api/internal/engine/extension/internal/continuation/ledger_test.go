package continuation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestAwaitReturnsTheCompletedValue(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	id := table.Waiter.Pending(git, timeout, []byte(fallback), topic)
	out, _ := startAwait(context.Background(), table, id, timeout, clock)
	require.NoError(t, table.Settler.Complete(git, id, []byte("comments")))
	got := <-out
	require.NoError(t, got.err)
	require.Equal(t, []byte("comments"), got.value)
}

func TestAwaitAnswersOnTimeoutAtTheCappedDeadline(t *testing.T) {
	tests := []struct {
		name      string
		timeout   time.Duration
		limit     time.Duration
		wantArmed time.Duration
	}{
		{name: "extension deadline", timeout: 50 * time.Second, limit: 600 * time.Second, wantArmed: 50 * time.Second},
		{name: "provider cap", timeout: 50 * time.Second, limit: 25 * time.Second, wantArmed: 25 * time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := newFakeClock()
			table := continuation.New(clock)
			id := table.Waiter.Pending(git, tc.timeout, []byte(fallback), topic)
			out, armed := startAwait(context.Background(), table, id, tc.limit, clock)
			require.Equal(t, tc.wantArmed, armed)
			clock.fired <- clock.now
			got := <-out
			require.NoError(t, got.err)
			require.Equal(t, []byte(fallback), got.value)
		})
	}
}

func TestAwaitReturnsAnAlreadyCompletedValueWithoutWaiting(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	id := table.Waiter.Pending(git, timeout, []byte(fallback), topic)
	require.NoError(t, table.Settler.Complete(git, id, []byte("early")))
	clock.fired <- clock.now
	value, err := table.Waiter.Await(context.Background(), id, timeout)
	require.NoError(t, err)
	require.Equal(t, []byte("early"), value)
}

func TestAwaitEndsWhenTheCallerGoesAway(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	id := table.Waiter.Pending(git, timeout, []byte(fallback), topic)
	ctx, cancel := context.WithCancel(context.Background())
	out, _ := startAwait(ctx, table, id, timeout, clock)
	cancel()
	got := <-out
	require.ErrorIs(t, got.err, context.Canceled)
	require.Empty(t, table.Waiter.List(git, topic))
}

func TestAwaitRefusesAnUnknownID(t *testing.T) {
	table := continuation.New(newFakeClock())
	_, err := table.Waiter.Await(context.Background(), "git/w-7", timeout)
	require.ErrorIs(t, err, model.ErrInvalid)
}

func TestCompleteAndFailRefuseWhatTheCallerDoesNotOwn(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		id    string
	}{
		{name: "another extension", owner: other, id: "git/w-1"},
		{name: "unknown id", owner: git, id: "git/w-99"},
	}
	table := continuation.New(newFakeClock())
	table.Waiter.Pending(git, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name+" complete", func(t *testing.T) {
			require.ErrorIs(t, table.Settler.Complete(tc.owner, tc.id, nil), model.ErrInvalid)
		})
		t.Run(tc.name+" fail", func(t *testing.T) {
			require.ErrorIs(t, table.Settler.Fail(tc.owner, tc.id, "no"), model.ErrInvalid)
		})
	}
}

func TestCompleteSettlesOnlyOnce(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Waiter.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Settler.Complete(git, id, []byte("first")))
	require.ErrorIs(t, table.Settler.Complete(git, id, []byte("second")), model.ErrInvalid)
	value, err := table.Waiter.Await(context.Background(), id, timeout)
	require.NoError(t, err)
	require.Equal(t, []byte("first"), value)
}

func TestFailEndsTheParkedCallWithAnError(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Waiter.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Settler.Fail(git, id, "worktree removed"))
	_, err := table.Waiter.Await(context.Background(), id, timeout)
	require.ErrorIs(t, err, model.ErrFailed)
	require.ErrorContains(t, err, "worktree removed")
}

func TestPendingMintsIDsNamespacedToTheExtension(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  string
	}{
		{name: "first wait", owner: git, want: "git/w-1"},
		{name: "second wait of another extension", owner: other, want: "other/w-2"},
		{name: "third wait", owner: git, want: "git/w-3"},
	}
	table := continuation.New(newFakeClock())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, table.Waiter.Pending(tc.owner, timeout, []byte(fallback), topic))
		})
	}
}

func TestPendingPrunesWaitsPastTheirDeadline(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	stale := table.Waiter.Pending(git, time.Second, []byte(fallback), topic)
	clock.now = clock.now.Add(time.Minute)
	table.Waiter.Pending(git, timeout, []byte(fallback), topic)
	require.Error(t, table.Settler.Complete(git, stale, []byte("late")))
}

func TestListReturnsOpenWaitsOfTheOwnerOnTheTopic(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		topic string
		want  []string
	}{
		{name: "owner and topic", owner: git, topic: topic, want: []string{"git/w-1", "git/w-3"}},
		{name: "other topic", owner: git, topic: "worktree-b", want: []string{"git/w-2"}},
		{name: "other extension", owner: other, topic: topic, want: []string{"other/w-4"}},
		{name: "nothing open", owner: git, topic: "none", want: []string{}},
	}
	table := continuation.New(newFakeClock())
	table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(git, timeout, nil, "worktree-b")
	table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(other, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, table.Waiter.List(tc.owner, tc.topic))
		})
	}
}

func TestListSkipsCompletedAndExpiredWaits(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	done := table.Waiter.Pending(git, timeout, nil, topic)
	table.Waiter.Pending(git, time.Second, nil, topic)
	live := table.Waiter.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Settler.Complete(git, done, []byte("x")))
	clock.now = clock.now.Add(10 * time.Second)
	require.Equal(t, []string{live}, table.Waiter.List(git, topic))
}

const (
	git      = extension.ID("git")
	other    = extension.ID("other")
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
		value, err := table.Waiter.Await(ctx, id, limit)
		results <- awaited{value: value, err: err}
	}()
	return results, <-clock.armed
}

func TestNewStartsWithNoWaits(t *testing.T) {
	table := continuation.New(newFakeClock())
	require.Empty(t, table.Waiter.List(git, topic))
}

func TestDisableAnswersOnlyThatExtensionsWaitsWithItsName(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	gitWait := table.Waiter.Pending(git, timeout, nil, topic)
	otherWait := table.Waiter.Pending(other, timeout, nil, topic)
	table.Closer.Disable(git, "Git")
	_, err := table.Waiter.Await(context.Background(), gitWait, timeout)
	require.ErrorIs(t, err, continuation.ErrOff)
	require.EqualError(t, err, "Git is off")
	require.Equal(t, []string{otherWait}, table.Waiter.List(other, topic))
}

func TestShutdownEndsEveryParkedCallWithARetryableError(t *testing.T) {
	table := continuation.New(newFakeClock())
	ids := []string{table.Waiter.Pending(git, timeout, nil, topic), table.Waiter.Pending(other, timeout, nil, topic)}
	table.Closer.Shutdown()
	for _, id := range ids {
		_, err := table.Waiter.Await(context.Background(), id, timeout)
		require.ErrorIs(t, err, model.ErrUnavailable)
	}
}
