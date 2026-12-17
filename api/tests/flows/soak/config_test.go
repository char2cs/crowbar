package soak_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func TestDurationFrom(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr error
	}{
		{name: "unset", want: soak.DefaultDuration},
		{name: "blank", value: "  ", want: soak.DefaultDuration},
		{name: "hours", value: "72h", want: 72 * time.Hour},
		{name: "seconds", value: "45s", want: 45 * time.Second},
		{name: "zero", value: "0s", wantErr: soak.ErrNoDuration},
		{name: "negative", value: "-1m", wantErr: soak.ErrNoDuration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := soak.DurationFrom(func(string) string { return tt.value })

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDurationFromRejectsGarbage(t *testing.T) {
	_, err := soak.DurationFrom(func(string) string { return "soon" })

	require.Error(t, err)
}

func TestPlanWindow(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		warmup   time.Duration
		interval time.Duration
	}{
		{name: "smoke run halves", duration: 20 * time.Second, warmup: 10 * time.Second, interval: time.Second},
		{name: "just under the threshold", duration: 119 * time.Minute, warmup: 119 * time.Minute / 2, interval: 29750 * time.Millisecond},
		{name: "nightly", duration: 8 * time.Hour, warmup: time.Hour, interval: time.Minute},
		{name: "weekly", duration: 72 * time.Hour, warmup: time.Hour, interval: time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			window := soak.PlanWindow(tt.duration)

			assert.Equal(t, tt.warmup, window.Warmup)
			assert.Equal(t, tt.duration, window.Duration)
			assert.Equal(t, tt.interval, window.Interval())
		})
	}
}

func TestRequireFakes(t *testing.T) {
	tests := []struct {
		name    string
		fakes   string
		wantErr error
	}{
		{name: "unset refuses", wantErr: soak.ErrNoFakes},
		{name: "set passes", fakes: t.TempDir()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CROWBAR_FLOWS_FAKES", tt.fakes)

			err := soak.RequireFakes()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
