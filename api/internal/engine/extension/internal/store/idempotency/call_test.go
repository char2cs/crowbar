package idempotency_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

var errBoom = errors.New("boom")

type counter struct {
	runs     atomic.Int32
	result   []byte
	failures int32
}

func (c *counter) run(
	_ context.Context,
) (
	[]byte,
	error,
) {
	if c.runs.Add(1) <= c.failures {
		return nil, errBoom
	}
	return c.result, nil
}

type blocker struct {
	counter
	started chan struct{}
	release chan struct{}
}

func newBlocker() *blocker {
	return &blocker{
		counter: counter{result: []byte("shared")},
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (b *blocker) run(
	ctx context.Context,
) (
	[]byte,
	error,
) {
	b.runs.Add(1)
	close(b.started)
	select {
	case <-b.release:
		return b.result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type callOutcome struct {
	result []byte
	err    error
}

func callAsync(
	store *idempotency.Store,
	run idempotency.Run,
	outcomes chan<- callOutcome,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	result, err := store.Call(context.Background(), "k", run)
	outcomes <- callOutcome{result: result, err: err}
}

func TestCallReplaysFinishedResult(t *testing.T) {
	ctx := context.Background()
	records := newMemoryRecords()
	clock := newFakeClock()
	c := &counter{result: []byte("done")}

	first, err := idempotency.New(records, clock).Call(ctx, "seg/sess/1", c.run)
	require.NoError(t, err)
	again, err := idempotency.New(records, clock).Call(ctx, "seg/sess/1", c.run)
	require.NoError(t, err)

	require.Equal(t, []byte("done"), first)
	require.Equal(t, first, again)
	require.EqualValues(t, 1, c.runs.Load())

	clock.advance(idempotency.Retention)
	_, err = idempotency.New(records, clock).Call(ctx, "seg/sess/1", c.run)
	require.NoError(t, err)
	require.EqualValues(t, 2, c.runs.Load())
}

func TestCallDoesNotStoreFailures(t *testing.T) {
	ctx := context.Background()
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	c := &counter{result: []byte("ok"), failures: 1}

	_, err := store.Call(ctx, "k", c.run)
	require.ErrorIs(t, err, errBoom)
	got, err := store.Call(ctx, "k", c.run)

	require.NoError(t, err)
	require.Equal(t, []byte("ok"), got)
}

func TestCallJoinsInFlight(t *testing.T) {
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	leader := newBlocker()
	joiner := &counter{failures: 1}
	outcomes := make(chan callOutcome, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go callAsync(store, leader.run, outcomes, &wg)
	<-leader.started
	wg.Add(1)
	go callAsync(store, joiner.run, outcomes, &wg)
	close(leader.release)
	wg.Wait()
	close(outcomes)

	for outcome := range outcomes {
		require.NoError(t, outcome.err)
		require.Equal(t, []byte("shared"), outcome.result)
	}
	require.EqualValues(t, 1, leader.runs.Load())
	require.Zero(t, joiner.runs.Load())
}

func TestCallStopsWaitingWhenContextEnds(t *testing.T) {
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	stuck := newBlocker()
	defer close(stuck.release)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := store.Call(ctx, "k", stuck.run)

	require.ErrorIs(t, err, context.Canceled)
}
