package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
)

var _ idempotency.Store = (*store.IdempotencyStore)(nil)

type reserveCase struct {
	name     string
	prior    bool
	complete bool
	want     idempotency.Outcome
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
		{"first use is reserved", false, false, idempotency.Outcome{State: idempotency.Reserved}},
		{"repeat while running is pending", true, false, idempotency.Outcome{State: idempotency.Pending}},
		{"repeat after complete replays the result", true, true, idempotency.Outcome{State: idempotency.Completed, Result: []byte("first")}},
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
