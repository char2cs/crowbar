package idempotency_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

type memoryRecords struct {
	mu    sync.Mutex
	items map[string]idempotency.Record
}

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{items: map[string]idempotency.Record{}}
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*idempotency.Record,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	return &item, nil
}

func (m *memoryRecords) Save(
	_ context.Context,
	item idempotency.Record,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Key] = item
	return nil
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memoryRecords) size() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Unix(1_700_000_000, 0)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	d time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestNewStoresThroughTheGivenRecords(t *testing.T) {
	records := newMemoryRecords()
	store := idempotency.New(records, newFakeClock())

	require.NoError(t, store.Ledger.Remember(context.Background(), idempotency.WriteKey{Call: "k"}, nil, []byte("r")))
	require.Equal(t, 1, records.size())
}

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
	store idempotency.Store,
	run idempotency.Run,
	outcomes chan<- callOutcome,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	result, err := store.Calls.Call(context.Background(), "k", run)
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
		got, err := idempotency.New(records, clock).Calls.Call(context.Background(), "seg/sess/1", c.run)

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

	_, err := store.Calls.Call(ctx, "k", stuck.run)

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
		_, err := store.Calls.Call(leaderCtx, "k", leader.run)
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

func TestEntriesExpireAfterRetentionAndSurviveRestart(t *testing.T) {
	key := idempotency.WriteKey{Call: "k", Import: "events.emit"}
	tests := []struct {
		name    string
		elapsed time.Duration
		kept    bool
	}{
		{name: "just before expiry", elapsed: idempotency.Retention - time.Nanosecond, kept: true},
		{name: "at expiry", elapsed: idempotency.Retention},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			records := newMemoryRecords()
			clock := newFakeClock()
			require.NoError(t, idempotency.New(records, clock).Ledger.Remember(ctx, key, []byte("a"), []byte("r")))
			clock.advance(tt.elapsed)

			_, _, err := idempotency.New(records, clock).Ledger.Replay(ctx, key, []byte("different"))

			require.Equal(t, tt.kept, err != nil)
			require.Equal(t, tt.kept, records.size() == 1)
		})
	}
}

func replayKey() idempotency.WriteKey {
	return idempotency.WriteKey{Call: "k", Import: "threads.create", Ordinal: 2}
}

func rememberedStore(
	t *testing.T,
) idempotency.Store {
	t.Helper()
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	require.NoError(t, store.Ledger.Remember(context.Background(), replayKey(), []byte("a"), []byte("first")))
	return store
}

func emptyStore(
	t *testing.T,
) idempotency.Store {
	t.Helper()
	return idempotency.New(newMemoryRecords(), newFakeClock())
}

func TestReplay(t *testing.T) {
	tests := []struct {
		name      string
		store     func(*testing.T) idempotency.Store
		args      []byte
		wantFound bool
		wantGot   []byte
		wantErr   error
	}{
		{name: "without earlier write", store: emptyStore, args: []byte("a")},
		{name: "same arguments return first result", store: rememberedStore, args: []byte("a"), wantFound: true, wantGot: []byte("first")},
		{name: "different arguments diverge", store: rememberedStore, args: []byte("b"), wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found, err := tt.store(t).Ledger.Replay(context.Background(), replayKey(), tt.args)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantFound, found)
			require.Equal(t, tt.wantGot, got)
		})
	}
}
