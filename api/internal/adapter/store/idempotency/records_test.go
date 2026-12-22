package idempotency_test

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	middleware "github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	domain "github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

const halfTTL = idempotency.TTL / 2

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

var _ middleware.Store = idempotency.Store(nil)

type beginCase struct {
	name      string
	reserved  bool
	completed bool
	elapsed   time.Duration
	client    string
	digest    string
	state     idempotency.State
	want      []byte
	err       error
}

func newIdempotency(
	t *testing.T,
) (
	records idempotency.Store,
	clock *fakeClock,
) {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "idem.db"))
	require.NoError(t, err)
	clock = &fakeClock{now: time.Unix(1_700_000_000, 0)}
	records, err = idempotency.New(db, clock.Now)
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
			state:  idempotency.Reserved,
		},
		{
			name:     "repeat while running is pending",
			reserved: true,
			client:   "c1",
			digest:   "d1",
			state:    idempotency.Pending,
		},
		{
			name:      "repeat after complete returns the first result",
			completed: true,
			client:    "c1",
			digest:    "d1",
			state:     idempotency.Completed,
			want:      []byte("first"),
		},
		{
			name:      "other client has its own key space",
			completed: true,
			client:    "c2",
			digest:    "d2",
			state:     idempotency.Reserved,
		},
		{
			name:      "same key different digest conflicts",
			completed: true,
			client:    "c1",
			digest:    "other",
			err:       idempotency.ErrConflict,
		},
		{
			name:      "expired key reserves again",
			completed: true,
			elapsed:   idempotency.TTL,
			client:    "c1",
			digest:    "other",
			state:     idempotency.Reserved,
		},
		{
			name:      "just before expiry still replays",
			completed: true,
			elapsed:   idempotency.TTL - time.Nanosecond,
			client:    "c1",
			digest:    "d1",
			state:     idempotency.Completed,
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
	records idempotency.Store,
	reserved *atomic.Int32,
	pending *atomic.Int32,
) {
	got, err := records.Begin(context.Background(), "c1", "k1", "d1")
	if err != nil {
		return
	}
	if got.State == idempotency.Reserved {
		reserved.Add(1)
	}
	if got.State == idempotency.Pending {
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
	require.ErrorIs(t, err, idempotency.ErrNotReserved)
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
	require.Equal(t, idempotency.Pending, again.State)
}

func TestNewIdempotencyStoreKeepsTheStoredSchemaNames(t *testing.T) {
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "idem.db"))
	require.NoError(t, err)

	_, err = idempotency.New(db, (&fakeClock{}).Now)

	require.NoError(t, err)
	var names []string
	require.NoError(t, db.Raw("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").Scan(&names).Error)
	require.Equal(t, []string{"idempotency_records", "idx_idempotency_records_expires_at"}, names)
}

type reserveCase struct {
	name     string
	prior    bool
	complete bool
	want     domain.Outcome
}

func runReserveCase(
	t *testing.T,
	tt reserveCase,
) {
	t.Helper()
	ctx := context.Background()
	records, _ := newIdempotency(t)
	if tt.prior {
		_, err := records.Reserve(ctx, "c1", "k1")
		require.NoError(t, err)
	}
	if tt.complete {
		require.NoError(t, records.Complete(ctx, "c1", "k1", []byte("first")))
	}

	got, err := records.Reserve(ctx, "c1", "k1")

	require.NoError(t, err)
	require.Equal(t, tt.want, got)
}

func TestIdempotencyReserve(t *testing.T) {
	tests := []reserveCase{
		{"first use is reserved", false, false, domain.Outcome{State: domain.Reserved}},
		{"repeat while running is pending", true, false, domain.Outcome{State: domain.Pending}},
		{"repeat after complete replays the result", true, true, domain.Outcome{State: domain.Completed, Result: []byte("first")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runReserveCase(t, tt) })
	}
}

func TestIdempotencyReserveWrapsFailures(t *testing.T) {
	records, _ := newIdempotency(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := records.Reserve(ctx, "c1", "k1")

	require.ErrorContains(t, err, "idempotency: reserve")
}
