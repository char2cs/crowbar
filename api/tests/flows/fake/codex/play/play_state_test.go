package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestPlayPlan(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: plan, message: Plan, steps: [{text: a, status: completed}, {text: b, status: in_progress}, {text: c, status: pending}, {text: d}]}]\n")
	r.Begin()
	update := testkit.Find(r.Turn("go"), "turn/plan/updated")
	require.Equal(t, "Plan", update.Params["explanation"])
	require.Equal(t, []any{
		map[string]any{"step": "a", "status": "completed"},
		map[string]any{"step": "b", "status": "inProgress"},
		map[string]any{"step": "c", "status": "pending"},
		map[string]any{"step": "d", "status": "pending"},
	}, update.Params["plan"])
	testkit.RequireShape(t, "plan", update.Params, testkit.FixtureParams(t, "turn_plan_updated.json"))
}

func TestPlayDiff(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: diff, text: 'diff --git a b'}]\n")
	r.Begin()
	update := testkit.Find(r.Turn("go"), "turn/diff/updated")
	require.Equal(t, "diff --git a b", update.Params["diff"])
	testkit.RequireShape(t, "diff", update.Params, testkit.FixtureParams(t, "turn_diff_updated.schema.json"))
}

func TestPlayTelemetry(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantUsage  bool
		wantLimits bool
	}{
		{
			name:       "tokens, context and limits",
			source:     "steps: [{do: telemetry, input_tokens: 80000, output_tokens: 4200, context: {used_tokens: 80000, capacity_tokens: 200000}, rate_limits: {five_hour: {used_percent: 35, resets_at: 1795000000}, seven_day: {used_percent: 12, resets_at: 1795400000}}}]\n",
			wantUsage:  true,
			wantLimits: true,
		},
		{name: "tokens only", source: "steps: [{do: telemetry, input_tokens: 5}]\n", wantUsage: true},
		{name: "limits only", source: "steps: [{do: telemetry, rate_limits: {five_hour: {used_percent: 1, resets_at: 2}}}]\n", wantLimits: true},
		{name: "nothing to report", source: "steps: [{do: telemetry, model: {id: m}}]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			usage := testkit.Find(messages, "thread/tokenUsage/updated")
			limits := testkit.Find(messages, "account/rateLimits/updated")
			require.Equal(t, tc.wantUsage, usage.Method != "")
			require.Equal(t, tc.wantLimits, limits.Method != "")
		})
	}
}

func TestPlayTelemetryKeepsTheRecordedWireShape(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: telemetry, input_tokens: 5, output_tokens: 2, context: {used_tokens: 7, capacity_tokens: 100}, rate_limits: {five_hour: {used_percent: 1, resets_at: 2}}}]\n")
	r.Begin()
	messages := r.Turn("go")
	testkit.RequireShape(t, "usage", testkit.Find(messages, "thread/tokenUsage/updated").Params, testkit.FixtureParams(t, "thread_tokenUsage_updated.json"))
	testkit.RequireShape(t, "limits", testkit.Find(messages, "account/rateLimits/updated").Params, testkit.FixtureParams(t, "account_rateLimits_updated.json"))
}

func TestPlayTelemetryValues(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: telemetry, input_tokens: 80000, output_tokens: 4200, context: {used_tokens: 81000, capacity_tokens: 200000}, rate_limits: {five_hour: {used_percent: 35, resets_at: 7}, seven_day: {used_percent: 12, resets_at: 9}}}]\n")
	r.Begin()
	messages := r.Turn("go")
	usage := testkit.Find(messages, "thread/tokenUsage/updated").Params["tokenUsage"]
	require.EqualValues(t, 84200, testkit.At(usage, "total", "totalTokens"))
	require.EqualValues(t, 80000, testkit.At(usage, "total", "inputTokens"))
	require.EqualValues(t, 4200, testkit.At(usage, "total", "outputTokens"))
	require.EqualValues(t, 81000, testkit.At(usage, "last", "totalTokens"))
	require.EqualValues(t, 200000, testkit.At(usage, "modelContextWindow"))
	limits := testkit.Find(messages, "account/rateLimits/updated").Params["rateLimits"]
	require.EqualValues(t, 35, testkit.At(limits, "primary", "usedPercent"))
	require.EqualValues(t, 300, testkit.At(limits, "primary", "windowDurationMins"))
	require.EqualValues(t, 9, testkit.At(limits, "secondary", "resetsAt"))
	require.EqualValues(t, 10080, testkit.At(limits, "secondary", "windowDurationMins"))
}

func TestPlayCompact(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: compact, ms: 800}, {do: text, text: Compacted., stream: false}]\n")
	r.Begin()
	messages := r.Turn("go")
	require.Equal(t, []string{"item/started:contextCompaction", "item/completed:contextCompaction", "item/started:agentMessage", "item/completed:agentMessage"}, testkit.PlayedItems(messages))
	require.Equal(t, []int{800}, r.Pauses.Recorded())
	testkit.RequireShape(t, "compaction", testkit.Items(messages, "item/started", "contextCompaction")[0], testkit.FixtureParams(t, "item_started.contextCompaction.json")["item"])
}
