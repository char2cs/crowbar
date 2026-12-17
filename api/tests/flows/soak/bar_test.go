package soak_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func steady(
	count int,
	step time.Duration,
) (
	series soak.Series,
) {
	for index := range count {
		series = append(series, soak.Sample{At: time.Duration(index) * step, PID: 11, RSSKiB: 50000, Goroutines: 200})
	}
	return series
}

func lift(
	series soak.Series,
	kib int64,
) {
	for index := len(series) - 4; index < len(series); index++ {
		series[index].RSSKiB += kib
	}
}

func TestVerifyIgnoresASawtoothEndpoint(t *testing.T) {
	series := steady(21, 30*time.Minute)
	series[len(series)-1].RSSKiB += 20 * 1024

	require.NoError(t, soak.Verify(series, soak.Window{Warmup: 2 * time.Hour, Duration: 10 * time.Hour}))
}

func TestVerify(t *testing.T) {
	window := soak.Window{Warmup: 2 * time.Hour, Duration: 10 * time.Hour}
	tests := []struct {
		name    string
		mutate  func(soak.Series)
		wantErr string
	}{
		{name: "steady run passes", mutate: func(soak.Series) {}},
		{name: "growth inside the allowance", mutate: func(s soak.Series) { lift(s, 8*1024) }},
		{name: "rss leak", mutate: func(s soak.Series) { lift(s, 20*1024) }, wantErr: "rss median grew"},
		{name: "warm-up growth is excluded", mutate: func(s soak.Series) { s[0].RSSKiB = 1 }},
		{name: "goroutine leak", mutate: func(s soak.Series) { s[len(s)-2].Goroutines = 400 }, wantErr: "goroutines ranged"},
		{name: "goroutines inside the band", mutate: func(s soak.Series) { s[len(s)-2].Goroutines = 208 }},
		{name: "dead letters", mutate: func(s soak.Series) { s[len(s)-1].DeadLetters = 2 }, wantErr: "2 dead letters"},
		{name: "expired leases", mutate: func(s soak.Series) { s[len(s)-1].ExpiredLeases = 1 }, wantErr: "1 expired leases"},
		{name: "restart", mutate: func(s soak.Series) { s[len(s)-1].PID = 12 }, wantErr: "1 engine restarts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(21, 30*time.Minute)
			tt.mutate(series)

			err := soak.Verify(series, window)

			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, soak.ErrBar)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestVerifyNeedsSamplesAfterWarmup(t *testing.T) {
	err := soak.Verify(steady(3, time.Minute), soak.Window{Warmup: time.Hour, Duration: 2 * time.Hour})

	require.ErrorIs(t, err, soak.ErrTooFewSamples)
}

func TestVerifyScalesTheRSSAllowanceWithTheWindow(t *testing.T) {
	tests := []struct {
		name    string
		growth  int64
		wantErr bool
	}{
		{name: "inside one MiB an hour", growth: 30 * 1024},
		{name: "past one MiB an hour", growth: 41 * 1024, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(5, 10*time.Hour)
			series[len(series)-1].RSSKiB += tt.growth

			err := soak.Verify(series, soak.Window{Duration: 40 * time.Hour})

			if tt.wantErr {
				require.ErrorIs(t, err, soak.ErrBar)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestVerifyMeasuresRSSOnlyAfterTheFullWarmup(t *testing.T) {
	tests := []struct {
		name    string
		window  soak.Window
		wantErr bool
	}{
		{name: "smoke run is inside the warm-up", window: soak.PlanWindow(8 * time.Minute)},
		{name: "just under the threshold", window: soak.PlanWindow(119 * time.Minute)},
		{name: "nightly", window: soak.PlanWindow(8 * time.Hour), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(21, tt.window.Duration/20)
			lift(series, 20*1024)

			err := soak.Verify(series, tt.window)

			if tt.wantErr {
				require.ErrorIs(t, err, soak.ErrBar)
				return
			}
			require.NoError(t, err)
		})
	}
}
