package runtime_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/telemetry"
)

func TestTelemetry_AcceptsBothTransports(t *testing.T) {
	d := valid()
	d.Telemetry = &telemetry.Spec{
		Callback: &telemetry.CallbackSpec{
			Format: "json",
			Fields: map[string]string{telemetry.FactContextUsedPercent: "ctx.pct"},
			RateLimits: []telemetry.RateLimitMap{
				{ID: "five_hour", UsedPercent: "rl.five.pct"},
			},
		},
		Probe: &telemetry.ProbeSpec{
			Format:  "json",
			Command: []string{"debug", "models"},
			Fields:  map[string]string{telemetry.FactContextCapacityTokens: "models.0.context_window"},
		},
	}
	require.NoError(t, rule.Apply(d))
}

func TestTelemetry_RejectsTheBrokenShapes(t *testing.T) {
	base := func() *telemetry.Spec {
		return &telemetry.Spec{Callback: &telemetry.CallbackSpec{
			Format: "json",
			Fields: map[string]string{telemetry.FactContextUsedPercent: "ctx.pct"},
		}}
	}
	testCases := []struct {
		name    string
		mutate  func(*telemetry.Spec)
		wantMsg string
	}{
		{"no transport", func(s *telemetry.Spec) { s.Callback = nil }, "declares no transport"},
		{
			"callback format",
			func(s *telemetry.Spec) { s.Callback.Format = "toml" },
			"callback has unsupported format",
		},
		{"callback maps nothing", func(s *telemetry.Spec) { s.Callback.Fields = nil }, "maps no fields"},
		{
			"callback maps an unknown fact",
			func(s *telemetry.Spec) { s.Callback.Fields = map[string]string{"context.vibes": "x"} },
			"unknown fact",
		},
		{
			"callback fact with an empty path",
			func(s *telemetry.Spec) { s.Callback.Fields[telemetry.FactCostTotalUSD] = "" },
			"empty path",
		},
		{
			"rate-limit window with no id",
			func(s *telemetry.Spec) {
				s.Callback.RateLimits = []telemetry.RateLimitMap{{UsedPercent: "x"}}
			},
			"entry has no id",
		},
		{
			"duplicate rate-limit window",
			func(s *telemetry.Spec) {
				s.Callback.RateLimits = []telemetry.RateLimitMap{
					{ID: "w", UsedPercent: "x"}, {ID: "w", UsedPercent: "y"},
				}
			},
			"duplicate id",
		},
		{
			"rate-limit window mapping nothing",
			func(s *telemetry.Spec) { s.Callback.RateLimits = []telemetry.RateLimitMap{{ID: "w"}} },
			"maps nothing",
		},
		{
			"probe format",
			func(s *telemetry.Spec) {
				s.Probe = &telemetry.ProbeSpec{Format: "toml", Command: []string{"x"}}
			},
			"probe has unsupported format",
		},
		{
			"probe with no command",
			func(s *telemetry.Spec) {
				s.Probe = &telemetry.ProbeSpec{Format: "json"}
			},
			"command must be fixed non-empty argv",
		},
		{
			"templated probe command",
			func(s *telemetry.Spec) {
				s.Probe = &telemetry.ProbeSpec{Format: "json", Command: []string{"{id}"}}
			},
			"must be fixed argv",
		},
		{
			"probe maps nothing",
			func(s *telemetry.Spec) {
				s.Probe = &telemetry.ProbeSpec{Format: "json", Command: []string{"debug"}}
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
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestTelemetry_ProbeCommandCarryingAForbiddenFlagIsRejected(t *testing.T) {
	d := valid()
	d.Spawn.ForbidFlags = []string{"exec"}
	d.Telemetry = &telemetry.Spec{Probe: &telemetry.ProbeSpec{
		Format:  "json",
		Command: []string{"exec"},
		Fields:  map[string]string{telemetry.FactModelID: "m"},
	}}

	err := rule.Apply(d)

	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), "forbidden flag")
}
