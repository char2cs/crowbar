package continuation_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestAwaitReturnsTheCompletedValue(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	id := table.Pending(git, timeout, []byte(fallback), topic)
	out, _ := startAwait(context.Background(), table, id, timeout, clock)
	require.NoError(t, table.Complete(git, id, []byte("comments")))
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
			id := table.Pending(git, tc.timeout, []byte(fallback), topic)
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
	id := table.Pending(git, timeout, []byte(fallback), topic)
	require.NoError(t, table.Complete(git, id, []byte("early")))
	clock.fired <- clock.now
	value, err := table.Await(context.Background(), id, timeout)
	require.NoError(t, err)
	require.Equal(t, []byte("early"), value)
}

func TestAwaitEndsWhenTheCallerGoesAway(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	id := table.Pending(git, timeout, []byte(fallback), topic)
	ctx, cancel := context.WithCancel(context.Background())
	out, _ := startAwait(ctx, table, id, timeout, clock)
	cancel()
	got := <-out
	require.ErrorIs(t, got.err, context.Canceled)
	require.Empty(t, table.List(git, topic))
}

func TestAwaitRefusesAnUnknownID(t *testing.T) {
	table := continuation.New(newFakeClock())
	_, err := table.Await(context.Background(), "git/w-7", timeout)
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
	table.Pending(git, timeout, nil, topic)
	for _, tc := range tests {
		t.Run(tc.name+" complete", func(t *testing.T) {
			require.ErrorIs(t, table.Complete(tc.owner, tc.id, nil), model.ErrInvalid)
		})
		t.Run(tc.name+" fail", func(t *testing.T) {
			require.ErrorIs(t, table.Fail(tc.owner, tc.id, "no"), model.ErrInvalid)
		})
	}
}

func TestCompleteSettlesOnlyOnce(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Complete(git, id, []byte("first")))
	require.ErrorIs(t, table.Complete(git, id, []byte("second")), model.ErrInvalid)
	value, err := table.Await(context.Background(), id, timeout)
	require.NoError(t, err)
	require.Equal(t, []byte("first"), value)
}

func TestFailEndsTheParkedCallWithAnError(t *testing.T) {
	table := continuation.New(newFakeClock())
	id := table.Pending(git, timeout, nil, topic)
	require.NoError(t, table.Fail(git, id, "worktree removed"))
	_, err := table.Await(context.Background(), id, timeout)
	require.ErrorIs(t, err, model.ErrFailed)
	require.ErrorContains(t, err, "worktree removed")
}
