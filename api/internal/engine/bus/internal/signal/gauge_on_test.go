//go:build testhooks

package signal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

func beginUnits(
	gauge *signal.Gauge,
	count int,
) {
	for range count {
		gauge.Begin()
	}
}

func endUnits(
	gauge *signal.Gauge,
	units []int,
) {
	for _, n := range units {
		gauge.End(n)
	}
}

func waitInBackground(
	ctx context.Context,
	gauge *signal.Gauge,
) (
	result <-chan error,
) {
	woke := make(chan error, 1)
	go func() { woke <- gauge.Wait(ctx) }()
	return woke
}

func TestGaugeWaitReturnsOnceEveryBeganUnitEnded(t *testing.T) {
	tests := []struct {
		name  string
		begin int
		end   []int
	}{
		{name: "nothing begun"},
		{name: "one by one", begin: 3, end: []int{1, 1, 1}},
		{name: "released in bulk", begin: 3, end: []int{3}},
		{name: "released past zero", begin: 1, end: []int{5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gauge := signal.NewGauge()
			beginUnits(gauge, tt.begin)
			woke := waitInBackground(t.Context(), gauge)
			endUnits(gauge, tt.end)

			require.NoError(t, <-woke)
			assert.Equal(t, int64(tt.begin), gauge.Total())
		})
	}
}

func TestGaugeWaitHoldsWhileUnitsAreOpen(t *testing.T) {
	gauge := signal.NewGauge()
	gauge.Begin()
	gauge.Begin()
	gauge.End(1)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := gauge.Wait(ctx)

	require.ErrorIs(t, err, context.Canceled)
	gauge.End(1)
	require.NoError(t, gauge.Wait(t.Context()))
}

func TestGaugeTotalCountsEveryBegin(t *testing.T) {
	gauge := signal.NewGauge()
	gauge.Begin()
	gauge.End(1)
	gauge.Begin()

	assert.Equal(t, int64(2), gauge.Total())
}

func TestGaugeEndIgnoresNonPositiveUnits(t *testing.T) {
	tests := []struct {
		name  string
		units int
	}{
		{name: "zero", units: 0},
		{name: "negative", units: -4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gauge := signal.NewGauge()
			gauge.Begin()
			gauge.Begin()
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			gauge.End(tt.units)

			require.ErrorIs(t, gauge.Wait(ctx), context.Canceled)
		})
	}
}

func settled(
	t *testing.T,
	gauge *signal.Gauge,
) bool {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return gauge.Wait(ctx) == nil
}

func TestNextHoldsTheGaugeOpenUntilEnded(
	t *testing.T,
) {
	gauge := signal.NewGauge()
	q := signal.NewQueue(gauge)
	sig := signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"}
	for range 200 {
		q.Push(sig)
		q.Push(sig)
	}

	_, err := q.Next(t.Context())
	require.NoError(t, err)
	require.False(t, settled(t, gauge))
	gauge.End(1)

	require.True(t, settled(t, gauge))
}

func TestCloseSettlesQueuedSignalsAndDiscardsLaterOnes(
	t *testing.T,
) {
	gauge := signal.NewGauge()
	q := signal.NewQueue(gauge)
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/a"})
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/b"})
	require.False(t, settled(t, gauge))

	q.Close()
	q.Push(signal.Signal{Kind: "fs.changed", Space: "s1", Target: "/c"})

	require.True(t, settled(t, gauge))
	q.Close()
	require.True(t, settled(t, gauge))
}
