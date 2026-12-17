//go:build testhooks

package idle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/idle"
)

func beginUnits(
	gauge *idle.Gauge,
	count int,
) {
	for range count {
		gauge.Begin()
	}
}

func endUnits(
	gauge *idle.Gauge,
	units []int,
) {
	for _, n := range units {
		gauge.End(n)
	}
}

func waitInBackground(
	ctx context.Context,
	gauge *idle.Gauge,
) (
	woke <-chan error,
) {
	result := make(chan error, 1)
	go func() { result <- gauge.Wait(ctx) }()
	return result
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
			gauge := idle.NewGauge()
			beginUnits(gauge, tt.begin)
			woke := waitInBackground(t.Context(), gauge)
			endUnits(gauge, tt.end)

			require.NoError(t, <-woke)
			assert.Equal(t, int64(tt.begin), gauge.Total())
		})
	}
}

func TestGaugeWaitHoldsWhileUnitsAreOpen(t *testing.T) {
	gauge := idle.NewGauge()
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
	gauge := idle.NewGauge()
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
			gauge := idle.NewGauge()
			gauge.Begin()
			gauge.Begin()
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			gauge.End(tt.units)

			require.ErrorIs(t, gauge.Wait(ctx), context.Canceled)
		})
	}
}
