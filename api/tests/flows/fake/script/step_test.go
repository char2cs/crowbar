package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestStepUnmarshal(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantKind script.Kind
		wantNil  bool
		wantErr  error
	}{
		{name: "text", source: "{do: text, text: hello}", wantKind: script.KindText},
		{name: "echo", source: "{do: echo, prefix: 'you said: '}", wantKind: script.KindEcho},
		{name: "reason", source: "{do: reason, text: thinking}", wantKind: script.KindReason},
		{name: "sleep", source: "{do: sleep, ms: 10}", wantKind: script.KindSleep},
		{name: "hang", source: "{do: hang}", wantKind: script.KindHang, wantNil: true},
		{name: "garbage", source: "{do: garbage, event: tool_post, raw: '{not json'}", wantKind: script.KindGarbage},
		{name: "post", source: "{do: post, event: telemetry, body: {a: 1}}", wantKind: script.KindPost},
		{name: "tool", source: "{do: tool, name: Edit, ask: {message: Edit}}", wantKind: script.KindTool},
		{name: "ask", source: "{do: ask, message: Run it, parallel: 2}", wantKind: script.KindAsk},
		{name: "elicit", source: "{do: elicit, message: Pick}", wantKind: script.KindElicit},
		{name: "subagent", source: "{do: subagent, id: s, steps: [{do: text, text: hi}]}", wantKind: script.KindSubagent},
		{name: "plan", source: "{do: plan, steps: [{text: one, status: pending}]}", wantKind: script.KindPlan},
		{name: "plan step", source: "{do: plan-step, id: a}", wantKind: script.KindPlanStep},
		{name: "telemetry", source: "{do: telemetry, input_tokens: 4}", wantKind: script.KindTelemetry},
		{name: "diff", source: "{do: diff, text: '+a'}", wantKind: script.KindDiff},
		{name: "compact", source: "{do: compact, ms: 5}", wantKind: script.KindCompact},
		{name: "repeat", source: "{do: repeat, times: 2, steps: [{do: sleep}]}", wantKind: script.KindRepeat},
		{name: "slow exit", source: "{do: slow-exit, ms: 5}", wantKind: script.KindSlowExit},
		{name: "lose session", source: "{do: lose-session}", wantKind: script.KindLoseSession, wantNil: true},
		{name: "stop", source: "{do: stop, status: interrupted}", wantKind: script.KindStop},
		{name: "fail", source: "{do: fail, reason: nope}", wantKind: script.KindFail},
		{name: "screen", source: "{do: screen, text: banner}", wantKind: script.KindScreen},
		{name: "exit", source: "{do: exit, code: 2}", wantKind: script.KindExit},
		{name: "mcp", source: "{do: mcp, tool: browser_open}", wantKind: script.KindMCP},
		{name: "receipt", source: "{do: receipt, prefix: half}", wantKind: script.KindReceipt},
		{name: "refuse launch", source: "{do: refuse-launch, on: nope}", wantKind: script.KindRefuse, wantNil: true},
		{name: "draft", source: "{do: draft, text: half, caret_home: true}", wantKind: script.KindDraft},
		{name: "join", source: "{do: join}", wantKind: script.KindJoin, wantNil: true},
		{name: "ignore", source: "{do: ignore, on: nobody}", wantKind: script.KindIgnore, wantNil: true},
		{name: "quit stop", source: "{do: quit-stop, message: LATE}", wantKind: script.KindQuitStop},
		{name: "unknown kind", source: "{do: dance}", wantErr: script.ErrUnknownKind},
		{name: "missing do", source: "{text: hi}", wantErr: script.ErrMissingField},
		{name: "not a mapping", source: "[a]", wantErr: script.ErrNotMapping},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step script.Step
			err := yaml.Unmarshal([]byte(tc.source), &step)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantKind, step.Kind)
			require.Equal(t, tc.wantNil, step.Action == nil && err == nil)
		})
	}
}

func TestStepRejectsUnknownFields(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "unknown field", source: "{do: sleep, speed: 3}"},
		{name: "field on a bare kind", source: "{do: hang, ms: 3}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step script.Step
			require.Error(t, yaml.Unmarshal([]byte(tc.source), &step))
		})
	}
}

func TestStepValidate(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{name: "bare kind", source: "{do: hang}"},
		{name: "text without text", source: "{do: text}", wantErr: script.ErrMissingField},
		{name: "nested step", source: "{do: subagent, steps: [{do: tool}]}", wantErr: script.ErrMissingField},
		{name: "negative sleep", source: "{do: sleep, ms: -1}", wantErr: script.ErrNegativeCount},
		{name: "valid tool", source: "{do: tool, name: Read}"},
		{name: "conflicting receipt", source: "{do: receipt, blank: true, none: true}", wantErr: script.ErrConflictingReceipt},
		{name: "draft without text", source: "{do: draft}", wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step script.Step
			require.NoError(t, yaml.Unmarshal([]byte(tc.source), &step))
			require.ErrorIs(t, step.Validate(), tc.wantErr)
		})
	}
}
