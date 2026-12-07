package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestTelemetry_AcceptsBothTransports(t *testing.T) {
	d := valid()
	d.Telemetry = &spec.TelemetrySpec{
		Callback: &spec.TelemetryCallbackSpec{
			Format: "json",
			Fields: map[string]string{spec.FactContextUsedPercent: "ctx.pct"},
			RateLimits: []spec.TelemetryRateLimitMap{
				{ID: "five_hour", UsedPercent: "rl.five.pct"},
			},
		},
		Probe: &spec.TelemetryProbeSpec{
			Format:  "json",
			Command: []string{"debug", "models"},
			Fields:  map[string]string{spec.FactContextCapacityTokens: "models.0.context_window"},
		},
	}
	require.NoError(t, rule.Apply(d))
}

func TestTelemetry_RejectsTheBrokenShapes(t *testing.T) {
	base := func() *spec.TelemetrySpec {
		return &spec.TelemetrySpec{Callback: &spec.TelemetryCallbackSpec{
			Format: "json",
			Fields: map[string]string{spec.FactContextUsedPercent: "ctx.pct"},
		}}
	}
	testCases := []struct {
		name    string
		mutate  func(*spec.TelemetrySpec)
		wantMsg string
	}{
		{"no transport", func(s *spec.TelemetrySpec) { s.Callback = nil }, "declares no transport"},
		{
			"callback format",
			func(s *spec.TelemetrySpec) { s.Callback.Format = "toml" },
			"callback has unsupported format",
		},
		{"callback maps nothing", func(s *spec.TelemetrySpec) { s.Callback.Fields = nil }, "maps no fields"},
		{
			"callback maps an unknown fact",
			func(s *spec.TelemetrySpec) { s.Callback.Fields = map[string]string{"context.vibes": "x"} },
			"unknown fact",
		},
		{
			"callback fact with an empty path",
			func(s *spec.TelemetrySpec) { s.Callback.Fields[spec.FactCostTotalUSD] = "" },
			"empty path",
		},
		{
			"rate-limit window with no id",
			func(s *spec.TelemetrySpec) {
				s.Callback.RateLimits = []spec.TelemetryRateLimitMap{{UsedPercent: "x"}}
			},
			"entry has no id",
		},
		{
			"duplicate rate-limit window",
			func(s *spec.TelemetrySpec) {
				s.Callback.RateLimits = []spec.TelemetryRateLimitMap{
					{ID: "w", UsedPercent: "x"}, {ID: "w", UsedPercent: "y"},
				}
			},
			"duplicate id",
		},
		{
			"rate-limit window mapping nothing",
			func(s *spec.TelemetrySpec) { s.Callback.RateLimits = []spec.TelemetryRateLimitMap{{ID: "w"}} },
			"maps nothing",
		},
		{
			"probe format",
			func(s *spec.TelemetrySpec) {
				s.Probe = &spec.TelemetryProbeSpec{Format: "toml", Command: []string{"x"}}
			},
			"probe has unsupported format",
		},
		{
			"probe with no command",
			func(s *spec.TelemetrySpec) {
				s.Probe = &spec.TelemetryProbeSpec{Format: "json"}
			},
			"command must be fixed non-empty argv",
		},
		{
			"templated probe command",
			func(s *spec.TelemetrySpec) {
				s.Probe = &spec.TelemetryProbeSpec{Format: "json", Command: []string{"{id}"}}
			},
			"must be fixed argv",
		},
		{
			"probe maps nothing",
			func(s *spec.TelemetrySpec) {
				s.Probe = &spec.TelemetryProbeSpec{Format: "json", Command: []string{"debug"}}
			},
			"maps no fields",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Telemetry = base()
			tc.mutate(d.Telemetry)
			err := rule.Apply(d)
			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestTelemetry_ProbeCommandCarryingAForbiddenFlagIsRejected(t *testing.T) {
	d := valid()
	d.Spawn.ForbidFlags = []string{"exec"}
	d.Telemetry = &spec.TelemetrySpec{Probe: &spec.TelemetryProbeSpec{
		Format:  "json",
		Command: []string{"exec"},
		Fields:  map[string]string{spec.FactModelID: "m"},
	}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "forbidden flag")
}
