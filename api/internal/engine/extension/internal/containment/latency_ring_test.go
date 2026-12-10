package containment_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const ringSize = 256

func runMillis(
	t *testing.T,
	count int,
	each func(i int) int,
) (
	p50 time.Duration,
	p95 time.Duration,
) {
	t.Helper()
	c, clock := newFixture()
	for i := range count {
		runTimed(t, c, clock, time.Duration(each(i))*time.Millisecond)
	}
	return c.Latency(git)
}

func TestLatencyPercentiles(t *testing.T) {
	tests := []struct {
		name  string
		count int
		each  func(i int) int
		p50   time.Duration
		p95   time.Duration
	}{
		{name: "one call", count: 1, each: func(int) int { return 7 }, p50: 7 * time.Millisecond, p95: 7 * time.Millisecond},
		{name: "hundred ascending calls", count: 100, each: func(i int) int { return i + 1 }, p50: 50 * time.Millisecond, p95: 95 * time.Millisecond},
		{name: "order does not matter", count: 100, each: func(i int) int { return 100 - i }, p50: 50 * time.Millisecond, p95: 95 * time.Millisecond},
		{name: "ties", count: 10, each: func(int) int { return 3 }, p50: 3 * time.Millisecond, p95: 3 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p50, p95 := runMillis(t, tt.count, tt.each)

			require.Equal(t, tt.p50, p50)
			require.Equal(t, tt.p95, p95)
		})
	}
}

func TestLatencyDropsOldestCallsOnceFull(t *testing.T) {
	p50, p95 := runMillis(t, 2*ringSize, func(i int) int {
		if i < ringSize {
			return 900
		}
		return 3
	})

	require.Equal(t, 3*time.Millisecond, p50)
	require.Equal(t, 3*time.Millisecond, p95)
}

func TestLatencyKeepsTheWindowBoundary(t *testing.T) {
	p50, p95 := runMillis(t, ringSize+1, func(i int) int {
		if i == 0 {
			return 900
		}
		return 3
	})

	require.Equal(t, 3*time.Millisecond, p50)
	require.Equal(t, 3*time.Millisecond, p95)
}
