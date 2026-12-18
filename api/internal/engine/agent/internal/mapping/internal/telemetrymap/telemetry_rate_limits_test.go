package telemetrymap_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestTelemetryRateLimits_ResetTimeFormats(t *testing.T) {
	want := time.Date(2026, 8, 17, 15, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		raw  string
	}{
		{name: "unix seconds", raw: `{"pct":1,"resets":1786978800}`},
		{name: "RFC 3339", raw: `{"pct":1,"resets":"2026-08-17T15:00:00Z"}`},
	}
	d := withCallback(nil, descriptor.TelemetryRateLimitMap{ID: "w", UsedPercent: "pct", ResetsAt: "resets"})
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCallback(t, d, test.raw, descriptor.ChannelHooks)

			require.NoError(t, err)
			require.Len(t, got.RateLimits, 1)
			assert.Equal(t, want, got.RateLimits[0].ResetsAt.UTC())
		})
	}
}

func TestTelemetryRateLimits_OmitsAnUnreportedWindow(t *testing.T) {
	d := withCallback(
		map[string]string{descriptor.FactModelID: "model.id"},
		descriptor.TelemetryRateLimitMap{ID: "five_hour", UsedPercent: "rl.five.pct"},
		descriptor.TelemetryRateLimitMap{ID: "weekly", UsedPercent: "rl.weekly.pct"},
	)

	got, err := parseCallback(t, d, `{"model":{"id":"m"},"rl":{"five":{"pct":3}}}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	require.Len(t, got.RateLimits, 1)
	assert.Equal(t, "five_hour", got.RateLimits[0].ID)
}

func TestTelemetryRateLimits_AnUnparseableResetTimeIsAbsentRatherThanZero(t *testing.T) {
	d := withCallback(nil, descriptor.TelemetryRateLimitMap{ID: "w", UsedPercent: "pct", ResetsAt: "resets"})

	got, err := parseCallback(t, d, `{"pct":5,"resets":"soon"}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	require.Len(t, got.RateLimits, 1)
	assert.Nil(t, got.RateLimits[0].ResetsAt)
}

func TestTelemetryRateLimits_NoReportedWindowYieldsNil(t *testing.T) {
	d := withCallback(nil, descriptor.TelemetryRateLimitMap{ID: "w", UsedPercent: "pct"})

	got, err := parseCallback(t, d, `{}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.Nil(t, got.RateLimits)
}
