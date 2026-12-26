package telemetrymap_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

func contextFields() map[string]string {
	return map[string]string{
		descriptor.FactContextCapacityTokens: "cap",
		descriptor.FactContextUsedTokens:     "used",
		descriptor.FactContextUsedPercent:    "pct",
	}
}

func TestTelemetryFacts_AGroupWithOneReportedFactIsPresent(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactCostTotalUSD: "cost.total_cost_usd"})

	got, err := parseCallback(t, d, `{"cost":{"total_cost_usd":1.5}}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	require.NotNil(t, got.Cost)
	assert.InDelta(t, 1.5, *got.Cost.TotalUSD, 0.0001)
	assert.Nil(t, got.Cost.APIDurationMS)
	assert.Nil(t, got.Context)
	assert.Nil(t, got.Model)
}

func TestTelemetryFacts_ContextPercents(t *testing.T) {
	tests := []struct {
		name          string
		raw           string
		wantUsed      *float64
		wantRemaining *float64
	}{
		{name: "derived from tokens", raw: `{"cap":1000,"used":250}`, wantUsed: ptr(25.0), wantRemaining: ptr(75.0)},
		{name: "reported percentage wins", raw: `{"cap":1000,"used":250,"pct":31}`, wantUsed: ptr(31.0), wantRemaining: ptr(69.0)},
		{name: "zero capacity derives nothing", raw: `{"cap":0,"used":250}`},
		{name: "unknown capacity derives nothing", raw: `{"used":250}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCallback(t, withCallback(contextFields()), test.raw, descriptor.ChannelHooks)

			require.NoError(t, err)
			require.NotNil(t, got.Context)
			assertPercent(t, test.wantUsed, got.Context.UsedPercent)
			assertPercent(t, test.wantRemaining, got.Context.RemainingPercent)
		})
	}
}

func assertPercent(
	t *testing.T,
	want *float64,
	got *float64,
) {
	t.Helper()
	if want == nil {
		assert.Nil(t, got)
		return
	}
	require.NotNil(t, got)
	assert.InDelta(t, *want, *got, 0.0001)
}

func ptr(value float64) *float64 {
	return &value
}

func TestTelemetryFacts_ModelIdentity(t *testing.T) {
	d := withCallback(map[string]string{
		descriptor.FactModelID:          "id",
		descriptor.FactModelDisplayName: "name",
	})
	tests := []struct {
		name string
		raw  string
		want *telemetry.Identity
	}{
		{name: "both reported", raw: `{"id":"m","name":"M"}`, want: &telemetry.Identity{ID: "m", DisplayName: "M"}},
		{name: "only the name", raw: `{"name":"M"}`, want: &telemetry.Identity{DisplayName: "M"}},
		{name: "neither", raw: `{}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCallback(t, d, test.raw, descriptor.ChannelHooks)

			require.NoError(t, err)
			assert.Equal(t, test.want, got.Model)
		})
	}
}

func TestTelemetryDecode_PayloadShapes(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactModelID: "model.id"})
	tests := []struct {
		name string
		raw  string
		want *telemetry.Identity
	}{
		{name: "object payload", raw: `{"model":{"id":"m-1"}}`, want: &telemetry.Identity{ID: "m-1"}},
		{name: "empty payload", raw: ``},
		{name: "null payload", raw: `null`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCallback(t, d, test.raw, descriptor.ChannelHooks)

			require.NoError(t, err)
			assert.Equal(t, test.want, got.Model)
		})
	}
}

func TestTelemetryDecode_RejectsPayloadsThatAreNotAnObject(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactModelID: "model.id"})
	for _, raw := range []string{`[1]`, `{oops`} {
		t.Run(raw, func(t *testing.T) {
			_, err := parseCallback(t, d, raw, descriptor.ChannelHooks)

			require.Error(t, err)
		})
	}
}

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
