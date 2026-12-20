package phase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/phase"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

func steady(
	count int,
	step time.Duration,
) (
	series sampler.Series,
) {
	for index := range count {
		series = append(series, sampler.Sample{At: time.Duration(index) * step, PID: 11, RSSKiB: 50000, Goroutines: 200})
	}
	return series
}

func lift(
	series sampler.Series,
	kib int64,
) {
	for index := len(series) - 4; index < len(series); index++ {
		series[index].RSSKiB += kib
	}
}

func TestVerifyIgnoresASawtoothEndpoint(t *testing.T) {
	series := steady(21, 30*time.Minute)
	series[len(series)-1].RSSKiB += 20 * 1024

	require.NoError(t, phase.Verify(series, sampler.Window{Warmup: 2 * time.Hour, Duration: 10 * time.Hour}))
}

func TestVerify(t *testing.T) {
	window := sampler.Window{Warmup: 2 * time.Hour, Duration: 10 * time.Hour}
	tests := []struct {
		name    string
		mutate  func(sampler.Series)
		wantErr string
	}{
		{name: "steady run passes", mutate: func(sampler.Series) {}},
		{name: "growth inside the allowance", mutate: func(s sampler.Series) { lift(s, 8*1024) }},
		{name: "rss leak", mutate: func(s sampler.Series) { lift(s, 20*1024) }, wantErr: "rss median grew"},
		{name: "warm-up growth is excluded", mutate: func(s sampler.Series) { s[0].RSSKiB = 1 }},
		{name: "goroutine leak", mutate: func(s sampler.Series) { s[len(s)-2].Goroutines = 400 }, wantErr: "goroutines ranged"},
		{name: "goroutines inside the band", mutate: func(s sampler.Series) { s[len(s)-2].Goroutines = 208 }},
		{name: "dead letters", mutate: func(s sampler.Series) { s[len(s)-1].DeadLetters = 2 }, wantErr: "2 dead letters"},
		{name: "expired leases", mutate: func(s sampler.Series) { s[len(s)-1].ExpiredLeases = 1 }, wantErr: "1 expired leases"},
		{name: "restart", mutate: func(s sampler.Series) { s[len(s)-1].PID = 12 }, wantErr: "1 engine restarts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(21, 30*time.Minute)
			tt.mutate(series)

			err := phase.Verify(series, window)

			requireBar(t, err, tt.wantErr)
		})
	}
}

func TestVerifyNeedsSamplesAfterWarmup(t *testing.T) {
	err := phase.Verify(steady(3, time.Minute), sampler.Window{Warmup: time.Hour, Duration: 2 * time.Hour})

	require.ErrorIs(t, err, phase.ErrTooFewSamples)
}

func TestVerifyScalesTheRSSAllowanceWithTheWindow(t *testing.T) {
	tests := []struct {
		name    string
		growth  int64
		wantErr error
	}{
		{name: "inside one MiB an hour", growth: 30 * 1024},
		{name: "past one MiB an hour", growth: 41 * 1024, wantErr: phase.ErrBar},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(5, 10*time.Hour)
			series[len(series)-1].RSSKiB += tt.growth

			err := phase.Verify(series, sampler.Window{Duration: 40 * time.Hour})

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestVerifyMeasuresRSSOnlyAfterTheFullWarmup(t *testing.T) {
	tests := []struct {
		name    string
		window  sampler.Window
		wantErr error
	}{
		{name: "smoke run is inside the warm-up", window: sampler.PlanWindow(8 * time.Minute)},
		{name: "just under the threshold", window: sampler.PlanWindow(119 * time.Minute)},
		{name: "nightly", window: sampler.PlanWindow(8 * time.Hour), wantErr: phase.ErrBar},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			series := steady(21, tt.window.Duration/20)
			lift(series, 20*1024)

			err := phase.Verify(series, tt.window)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func requireBar(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, phase.ErrBar)
	assert.ErrorContains(t, err, want)
}
