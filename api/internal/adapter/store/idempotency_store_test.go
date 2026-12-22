package store_test

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

const halfTTL = store.IdempotencyTTL / 2

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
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

type beginCase struct {
	name      string
	reserved  bool
	completed bool
	elapsed   time.Duration
	client    string
	digest    string
	state     store.IdempotencyState
	want      []byte
	err       error
}

func newIdempotency(
	t *testing.T,
) (
	records *store.IdempotencyStore,
	clock *fakeClock,
) {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "idem.db"))
	require.NoError(t, err)
	clock = &fakeClock{now: time.Unix(1_700_000_000, 0)}
	records, err = store.NewIdempotencyStore(db, clock)
	require.NoError(t, err)
	return records, clock
}

func runBeginCase(
	t *testing.T,
	tt beginCase,
) {
	t.Helper()
	ctx := context.Background()
	records, clock := newIdempotency(t)
	if tt.reserved || tt.completed {
		_, err := records.Begin(ctx, "c1", "k1", "d1")
		require.NoError(t, err)
	}
	if tt.completed {
		require.NoError(t, records.Complete(ctx, "c1", "k1", []byte("first")))
	}
	clock.advance(tt.elapsed)
	got, err := records.Begin(ctx, tt.client, "k1", tt.digest)
	if tt.err != nil {
		require.ErrorIs(t, err, tt.err)
		require.ErrorContains(t, err, "k1")
		return
	}
	require.NoError(t, err)
	require.Equal(t, tt.state, got.State)
	require.Equal(t, tt.want, got.Result)
}

func TestIdempotencyBegin(t *testing.T) {
	tests := []beginCase{
		{
			name:   "first use reserves",
			client: "c1",
			digest: "d1",
			state:  store.IdempotencyReserved,
		},
		{
			name:     "repeat while running is pending",
			reserved: true,
			client:   "c1",
			digest:   "d1",
			state:    store.IdempotencyPending,
		},
		{
			name:      "repeat after complete returns the first result",
			completed: true,
			client:    "c1",
			digest:    "d1",
			state:     store.IdempotencyCompleted,
			want:      []byte("first"),
		},
		{
			name:      "other client has its own key space",
			completed: true,
			client:    "c2",
			digest:    "d2",
			state:     store.IdempotencyReserved,
		},
		{
			name:      "same key different digest conflicts",
			completed: true,
			client:    "c1",
			digest:    "other",
			err:       store.ErrIdempotencyConflict,
		},
		{
			name:      "expired key reserves again",
			completed: true,
			elapsed:   store.IdempotencyTTL,
			client:    "c1",
			digest:    "other",
			state:     store.IdempotencyReserved,
		},
		{
			name:      "just before expiry still replays",
			completed: true,
			elapsed:   store.IdempotencyTTL - time.Nanosecond,
			client:    "c1",
			digest:    "d1",
			state:     store.IdempotencyCompleted,
			want:      []byte("first"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runBeginCase(t, tt)
		})
	}
}

func beginAndTally(
	records *store.IdempotencyStore,
	reserved *atomic.Int32,
	pending *atomic.Int32,
) {
	got, err := records.Begin(context.Background(), "c1", "k1", "d1")
	if err != nil {
		return
	}
	if got.State == store.IdempotencyReserved {
		reserved.Add(1)
	}
	if got.State == store.IdempotencyPending {
		pending.Add(1)
	}
}

func TestIdempotencyBeginConcurrent(t *testing.T) {
	records, _ := newIdempotency(t)
	const callers = 16
	var reserved, pending atomic.Int32
	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			beginAndTally(records, &reserved, &pending)
		})
	}
	wg.Wait()
	require.EqualValues(t, 1, reserved.Load())
	require.EqualValues(t, callers-1, pending.Load())
}

func TestIdempotencyComplete(t *testing.T) {
	records, _ := newIdempotency(t)
	err := records.Complete(context.Background(), "c1", "missing", []byte("x"))
	require.ErrorIs(t, err, store.ErrIdempotencyNotReserved)
}

func TestIdempotencyExpire(t *testing.T) {
	ctx := context.Background()
	records, clock := newIdempotency(t)
	_, err := records.Begin(ctx, "c1", "old", "d")
	require.NoError(t, err)
	clock.advance(halfTTL)
	_, err = records.Begin(ctx, "c1", "young", "d")
	require.NoError(t, err)
	clock.advance(halfTTL)

	swept, err := records.Expire(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, swept)

	again, err := records.Begin(ctx, "c1", "young", "d")
	require.NoError(t, err)
	require.Equal(t, store.IdempotencyPending, again.State)
}

func TestNewIdempotencyStoreKeepsTheStoredSchemaNames(t *testing.T) {
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "idem.db"))
	require.NoError(t, err)

	_, err = store.NewIdempotencyStore(db, &fakeClock{})

	require.NoError(t, err)
	var names []string
	require.NoError(t, db.Raw("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").Scan(&names).Error)
	require.Equal(t, []string{"idempotency_records", "idx_idempotency_records_expires_at"}, names)
}
