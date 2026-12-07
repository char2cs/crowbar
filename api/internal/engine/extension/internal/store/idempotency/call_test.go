package idempotency_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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

func callEach(
	t *testing.T,
	c *counter,
	advances []time.Duration,
	wantErrs []error,
	wantResults [][]byte,
) {
	t.Helper()
	records := newMemoryRecords()
	clock := newFakeClock()
	for i, advance := range advances {
		clock.advance(advance)
		got, err := idempotency.New(records, clock).Call(context.Background(), "seg/sess/1", c.run)

		require.ErrorIs(t, err, wantErrs[i])
		require.Equal(t, wantResults[i], got)
	}
}

func TestCallStoresOnlySuccesses(t *testing.T) {
	tests := []struct {
		name        string
		failures    int32
		advances    []time.Duration
		wantErrs    []error
		wantResults [][]byte
		wantRuns    int32
	}{
		{
			name:        "finished result is replayed until retention ends",
			advances:    []time.Duration{0, 0, idempotency.Retention},
			wantErrs:    []error{nil, nil, nil},
			wantResults: [][]byte{[]byte("done"), []byte("done"), []byte("done")},
			wantRuns:    2,
		},
		{
			name:        "failure is not stored",
			failures:    1,
			advances:    []time.Duration{0, 0},
			wantErrs:    []error{errBoom, nil},
			wantResults: [][]byte{nil, []byte("done")},
			wantRuns:    2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &counter{result: []byte("done"), failures: tt.failures}

			callEach(t, c, tt.advances, tt.wantErrs, tt.wantResults)

			require.Equal(t, tt.wantRuns, c.runs.Load())
		})
	}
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

func TestCallLeaderCancelDoesNotAbortJoiner(t *testing.T) {
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	leader := newBlocker()
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	leaderDone := make(chan error, 1)
	joinerOut := make(chan callOutcome, 1)
	var wg sync.WaitGroup

	go func() {
		_, err := store.Call(leaderCtx, "k", leader.run)
		leaderDone <- err
	}()
	<-leader.started
	wg.Add(1)
	go callAsync(store, leader.run, joinerOut, &wg)
	cancelLeader()
	require.ErrorIs(t, <-leaderDone, context.Canceled)
	close(leader.release)
	wg.Wait()

	outcome := <-joinerOut
	require.NoError(t, outcome.err)
	require.Equal(t, []byte("shared"), outcome.result)
}
