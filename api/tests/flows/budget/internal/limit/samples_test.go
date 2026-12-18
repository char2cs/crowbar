package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func millis(
	values ...int,
) (
	samples limit.Samples,
) {
	for _, value := range values {
		samples = append(samples, time.Duration(value)*time.Millisecond)
	}
	return samples
}

func TestSamplesPercentile(t *testing.T) {
	tests := []struct {
		name    string
		samples limit.Samples
		percent int
		want    time.Duration
		found   bool
	}{
		{name: "empty", percent: limit.Percentile},
		{name: "single", samples: millis(7), percent: limit.Percentile, want: 7 * time.Millisecond, found: true},
		{name: "unordered p95 of twenty", samples: millis(20, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19), percent: limit.Percentile, want: 19 * time.Millisecond, found: true},
		{name: "p100 is the maximum", samples: millis(3, 9, 1), percent: 100, want: 9 * time.Millisecond, found: true},
		{name: "p50", samples: millis(4, 1, 3, 2), percent: 50, want: 2 * time.Millisecond, found: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := tc.samples.Percentile(tc.percent)
			require.Equal(t, tc.found, found)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSamplesPercentileKeepsOrder(t *testing.T) {
	samples := millis(3, 1, 2)
	_, _ = samples.Percentile(limit.Percentile)
	require.Equal(t, millis(3, 1, 2), samples)
}
