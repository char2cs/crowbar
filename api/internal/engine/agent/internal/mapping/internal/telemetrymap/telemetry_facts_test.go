package telemetrymap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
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
