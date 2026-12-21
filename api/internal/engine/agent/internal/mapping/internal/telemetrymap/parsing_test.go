package telemetrymap_test

import (
	"os"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func telemetryNow() time.Time {
	return time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)
}

func withCallback(
	fields map[string]string,
	windows ...descriptor.TelemetryRateLimitMap,
) *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID: "probe",
		Telemetry: &descriptor.TelemetrySpec{Callback: &descriptor.TelemetryCallbackSpec{
			Format: "json", Fields: fields, RateLimits: windows,
		}},
	}
}

func withProbe(
	format string,
	fields map[string]string,
) *descriptor.Descriptor {
	return &descriptor.Descriptor{ID: "codex", Telemetry: &descriptor.TelemetrySpec{
		Probe: &descriptor.TelemetryProbeSpec{
			Format:  format,
			Command: []string{"debug", "models"},
			Fields:  fields,
		},
	}}
}

func parseCallback(
	t *testing.T,
	d *descriptor.Descriptor,
	raw string,
	channel model.Channel,
) (
	telemetry.Telemetry,
	error,
) {
	t.Helper()
	return newParser(d).ParseTelemetry([]byte(raw), telemetryNow(), channel)
}

const claudeStatusLine = `{
  "context_window":{"context_window_size":200000,"used_percentage":19,
                    "remaining_percentage":81,"total_input_tokens":37117},
  "cost":{"total_cost_usd":0.0649,"total_api_duration_ms":8123},
  "rate_limits":{"five_hour":{"used_percentage":1,"resets_at":1786978800},
                 "seven_day":{"used_percentage":47,"resets_at":1787529600}},
  "model":{"id":"claude-haiku-4-5-20251001","display_name":"Haiku 4.5"}}`

func claudeTelemetryDescriptor() *descriptor.Descriptor {
	return withCallback(map[string]string{
		descriptor.FactContextCapacityTokens: "context_window.context_window_size",
		descriptor.FactContextUsedTokens:     "context_window.total_input_tokens",
		descriptor.FactContextUsedPercent:    "context_window.used_percentage",
		descriptor.FactContextRemainPercent:  "context_window.remaining_percentage",
		descriptor.FactCostTotalUSD:          "cost.total_cost_usd",
		descriptor.FactCostAPIDurationMS:     "cost.total_api_duration_ms",
		descriptor.FactModelID:               "model.id",
		descriptor.FactModelDisplayName:      "model.display_name",
	},
		descriptor.TelemetryRateLimitMap{
			ID: "five_hour", Label: "5-hour",
			UsedPercent: "rate_limits.five_hour.used_percentage", ResetsAt: "rate_limits.five_hour.resets_at",
		},
		descriptor.TelemetryRateLimitMap{
			ID: "seven_day", Label: "7-day",
			UsedPercent: "rate_limits.seven_day.used_percentage", ResetsAt: "rate_limits.seven_day.resets_at",
		},
	)
}

func TestTelemetryParser_ParseTelemetryMapsEveryReportedFact(t *testing.T) {
	got, err := parseCallback(t, claudeTelemetryDescriptor(), claudeStatusLine, descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.Equal(t, telemetryNow(), got.ObservedAt)
	assert.Equal(t, telemetry.SourceCallback, got.Source)
	require.NotNil(t, got.Context)
	assert.Equal(t, 200000, *got.Context.CapacityTokens)
	assert.Equal(t, 37117, *got.Context.UsedTokens)
	assert.InDelta(t, 19, *got.Context.UsedPercent, 0.001)
	assert.InDelta(t, 81, *got.Context.RemainingPercent, 0.001)
	require.NotNil(t, got.Cost)
	assert.InDelta(t, 0.0649, *got.Cost.TotalUSD, 0.00001)
	assert.Equal(t, 8123, *got.Cost.APIDurationMS)
	require.NotNil(t, got.Model)
	assert.Equal(t, "claude-haiku-4-5-20251001", got.Model.ID)
	assert.Equal(t, "Haiku 4.5", got.Model.DisplayName)
	require.Len(t, got.RateLimits, 2)
	assert.Equal(t, "five_hour", got.RateLimits[0].ID)
}

func TestTelemetryParser_ParseTelemetryAFreshSessionReportsNothingRatherThanZero(t *testing.T) {
	got, err := parseCallback(t, claudeTelemetryDescriptor(),
		`{"context_window":null,"cost":null,"model":null,"rate_limits":null}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.True(t, got.Empty())
}

func TestTelemetryParser_ParseTelemetryAnEmptyPayloadIsEmptyRatherThanAnError(t *testing.T) {
	got, err := parseCallback(t, withCallback(map[string]string{descriptor.FactModelID: "m"}), "", descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.True(t, got.Empty())
}

func TestTelemetryParser_ParseTelemetryRefusals(t *testing.T) {
	toml := withCallback(map[string]string{descriptor.FactModelID: "m"})
	toml.Telemetry.Callback.Format = "toml"
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		raw  string
		want error
	}{
		{name: "no telemetry declared", d: &descriptor.Descriptor{ID: "codex"}, raw: `{}`, want: telemetrymap.ErrUnsupported},
		{name: "nil descriptor", d: nil, raw: `{}`, want: telemetrymap.ErrUnsupported},
		{name: "unsupported format", d: toml, raw: `{}`, want: telemetrymap.ErrUnsupportedFormat},
		{
			name: "neither form declared",
			d: &descriptor.Descriptor{ID: "bare", Events: map[string]descriptor.EventSpec{
				"turn_stop": {In: descriptor.WireRef{"Stop"}, Map: descriptor.FieldMap{"message": descriptor.Paths("m")}},
			}},
			raw: `{}`, want: telemetrymap.ErrUnsupported,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parseCallback(t, test.d, test.raw, descriptor.ChannelHooks)

			assert.ErrorIs(t, err, test.want)
		})
	}
}

func TestTelemetryParser_ParseTelemetryRejectsMalformedBytes(t *testing.T) {
	_, err := parseCallback(t, withCallback(map[string]string{descriptor.FactModelID: "m"}), `{not json`, descriptor.ChannelHooks)

	assert.Error(t, err)
}

func TestTelemetryParser_ParseTelemetryFallsBackToTheTelemetryEvent(t *testing.T) {
	d := &descriptor.Descriptor{ID: "codex", Events: map[string]descriptor.EventSpec{
		"telemetry": {
			In: descriptor.WireRef{"thread/tokenUsage/updated"},
			Map: descriptor.FieldMap{
				descriptor.FactContextUsedTokens:     descriptor.Paths("tokenUsage.total.totalTokens"),
				descriptor.FactContextCapacityTokens: descriptor.Paths("tokenUsage.modelContextWindow"),
			},
		},
	}}
	raw := `{"threadId":"t1","tokenUsage":{
	  "total":{"totalTokens":120,"inputTokens":100,"outputTokens":20},
	  "modelContextWindow":272000}}`

	got, err := parseCallback(t, d, raw, descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.Equal(t, telemetry.SourceCallback, got.Source)
	require.NotNil(t, got.Context)
	assert.Equal(t, 120, *got.Context.UsedTokens)
	assert.Equal(t, 272000, *got.Context.CapacityTokens)
}

func TestTelemetryParser_ParseTelemetryTakesTheEventRateLimitWindows(t *testing.T) {
	d := &descriptor.Descriptor{ID: "x", Events: map[string]descriptor.EventSpec{
		"telemetry": {
			In:  descriptor.WireRef{"usage"},
			Map: descriptor.FieldMap{descriptor.FactModelID: descriptor.Paths("m")},
			RateLimits: []descriptor.RateLimitSpec{
				{ID: "daily", Label: "Daily", UsedPercent: "limits.pct", ResetsAt: "limits.reset"},
			},
		},
	}}

	got, err := parseCallback(t, d, `{"m":"id","limits":{"pct":12}}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	require.Len(t, got.RateLimits, 1)
	assert.Equal(t, "daily", got.RateLimits[0].ID)
	assert.Equal(t, "Daily", got.RateLimits[0].Label)
	assert.InDelta(t, 12, *got.RateLimits[0].UsedPercent, 0.001)
}

func TestTelemetryParser_ParseTelemetryReadsTheChannelBlockOfTheTelemetryEvent(t *testing.T) {
	d := &descriptor.Descriptor{ID: "wsprovider", Events: map[string]descriptor.EventSpec{
		"telemetry": {API: &descriptor.ChannelBlock{
			In: descriptor.WireRef{"session.usage"},
			Map: descriptor.FieldMap{
				descriptor.FactContextUsedTokens:     descriptor.Paths("payload.usage.context_used"),
				descriptor.FactContextCapacityTokens: descriptor.Paths("payload.usage.context_max"),
				descriptor.FactContextUsedPercent:    descriptor.Paths("payload.usage.context_percent"),
				descriptor.FactCostTotalUSD:          descriptor.Paths("payload.usage.cost_usd"),
				descriptor.FactModelID:               descriptor.Paths("payload.usage.model"),
			},
		}},
	}}
	raw := `{"session_id":"s1","type":"session.usage","payload":{"usage":{
	  "context_max":1000000,"context_percent":2,"context_used":19510,
	  "input":2,"output":4,"model":"m-1"}}}`

	got, err := parseCallback(t, d, raw, descriptor.ChannelAPI)

	require.NoError(t, err)
	require.NotNil(t, got.Context)
	assert.Equal(t, 19510, *got.Context.UsedTokens)
	assert.Equal(t, 1000000, *got.Context.CapacityTokens)
	assert.InDelta(t, 2, *got.Context.UsedPercent, 0.001)
	assert.Nil(t, got.Cost)
	assert.Equal(t, "m-1", got.Model.ID)

	_, err = parseCallback(t, d, raw, descriptor.ChannelHooks)
	assert.ErrorIs(t, err, telemetrymap.ErrUnsupported)
}

func TestTelemetryParser_ParseTelemetryTheCallbackBlockTakesPrecedenceOverTheEvent(t *testing.T) {
	d := withCallback(map[string]string{descriptor.FactContextUsedTokens: "v2.used"})
	d.Events = map[string]descriptor.EventSpec{"telemetry": {
		In:  descriptor.WireRef{"some/event"},
		Map: descriptor.FieldMap{descriptor.FactContextUsedTokens: descriptor.Paths("v3.used")},
	}}

	got, err := parseCallback(t, d, `{"v2":{"used":7},"v3":{"used":9}}`, descriptor.ChannelHooks)

	require.NoError(t, err)
	assert.Equal(t, 7, *got.Context.UsedTokens)
}

func TestTelemetryParser_ParseProbeMapsTheFactsOfTheProbeOutput(t *testing.T) {
	d := withProbe("json", map[string]string{descriptor.FactContextCapacityTokens: "context_window"})

	got, err := newParser(d).ParseProbe([]byte(`{"context_window":400000}`), telemetryNow())

	require.NoError(t, err)
	assert.Equal(t, telemetry.SourceProbe, got.Source)
	assert.Equal(t, telemetryNow(), got.ObservedAt)
	assert.Equal(t, 400000, *got.Context.CapacityTokens)
	assert.Empty(t, got.RateLimits)
}

func TestTelemetryParser_ParseProbeReadsTheRecordedFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/telemetry/probe_telemetry.json")
	require.NoError(t, err)
	d := withProbe("json", map[string]string{descriptor.FactContextCapacityTokens: "cap"})

	got, err := newParser(d).ParseProbe(raw, telemetryNow())

	require.NoError(t, err)
	assert.Equal(t, 4096, *got.Context.CapacityTokens)
}

func TestTelemetryParser_ParseProbeRefusals(t *testing.T) {
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		want error
	}{
		{name: "no probe declared", d: withCallback(map[string]string{descriptor.FactModelID: "m"}), want: telemetrymap.ErrUnsupported},
		{name: "no telemetry declared", d: &descriptor.Descriptor{}, want: telemetrymap.ErrUnsupported},
		{name: "nil descriptor", d: nil, want: telemetrymap.ErrUnsupported},
		{name: "unsupported format", d: withProbe("toml", map[string]string{descriptor.FactModelID: "m"}), want: telemetrymap.ErrUnsupportedFormat},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newParser(test.d).ParseProbe([]byte(`{}`), telemetryNow())

			assert.ErrorIs(t, err, test.want)
		})
	}
}

func resolveForTest(
	doc map[string]any,
	expr descriptor.Expr,
) (
	value any,
	found bool,
) {
	for _, branch := range expr {
		candidate, ok := mapwalk.Walk(doc, branch.Source())
		if !ok {
			continue
		}
		if !emptyForTest(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func emptyForTest(value any) bool {
	text, isText := value.(string)
	if isText {
		return text == ""
	}
	return value == nil
}

func newParser(d *descriptor.Descriptor) telemetrymap.Parser {
	return telemetrymap.NewParser(d, resolveForTest)
}
