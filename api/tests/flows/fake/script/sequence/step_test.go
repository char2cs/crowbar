package sequence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestStepUnmarshal(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantKind stepkind.Kind
		wantNil  bool
		wantErr  error
	}{
		{name: "text", source: "{do: text, text: hello}", wantKind: stepkind.KindText},
		{name: "echo", source: "{do: echo, prefix: 'you said: '}", wantKind: stepkind.KindEcho},
		{name: "reason", source: "{do: reason, text: thinking}", wantKind: stepkind.KindReason},
		{name: "sleep", source: "{do: sleep, ms: 10}", wantKind: stepkind.KindSleep},
		{name: "hang", source: "{do: hang}", wantKind: stepkind.KindHang, wantNil: true},
		{name: "garbage", source: "{do: garbage, event: tool_post, raw: '{not json'}", wantKind: stepkind.KindGarbage},
		{name: "post", source: "{do: post, event: telemetry, body: {a: 1}}", wantKind: stepkind.KindPost},
		{name: "tool", source: "{do: tool, name: Edit, ask: {message: Edit}}", wantKind: stepkind.KindTool},
		{name: "ask", source: "{do: ask, message: Run it, parallel: 2}", wantKind: stepkind.KindAsk},
		{name: "elicit", source: "{do: elicit, message: Pick}", wantKind: stepkind.KindElicit},
		{name: "subagent", source: "{do: subagent, id: s, steps: [{do: text, text: hi}]}", wantKind: stepkind.KindSubagent},
		{name: "plan", source: "{do: plan, steps: [{text: one, status: pending}]}", wantKind: stepkind.KindPlan},
		{name: "plan step", source: "{do: plan-step, id: a}", wantKind: stepkind.KindPlanStep},
		{name: "telemetry", source: "{do: telemetry, input_tokens: 4}", wantKind: stepkind.KindTelemetry},
		{name: "diff", source: "{do: diff, text: '+a'}", wantKind: stepkind.KindDiff},
		{name: "compact", source: "{do: compact, ms: 5}", wantKind: stepkind.KindCompact},
		{name: "repeat", source: "{do: repeat, times: 2, steps: [{do: sleep}]}", wantKind: stepkind.KindRepeat},
		{name: "slow exit", source: "{do: slow-exit, ms: 5}", wantKind: stepkind.KindSlowExit},
		{name: "lose session", source: "{do: lose-session}", wantKind: stepkind.KindLoseSession, wantNil: true},
		{name: "stop", source: "{do: stop, status: interrupted}", wantKind: stepkind.KindStop},
		{name: "fail", source: "{do: fail, reason: nope}", wantKind: stepkind.KindFail},
		{name: "screen", source: "{do: screen, text: banner}", wantKind: stepkind.KindScreen},
		{name: "exit", source: "{do: exit, code: 2}", wantKind: stepkind.KindExit},
		{name: "mcp", source: "{do: mcp, tool: browser_open}", wantKind: stepkind.KindMCP},
		{name: "receipt", source: "{do: receipt, prefix: half}", wantKind: stepkind.KindReceipt},
		{name: "refuse launch", source: "{do: refuse-launch, on: nope}", wantKind: stepkind.KindRefuse, wantNil: true},
		{name: "draft", source: "{do: draft, text: half, caret_home: true}", wantKind: stepkind.KindDraft},
		{name: "join", source: "{do: join}", wantKind: stepkind.KindJoin, wantNil: true},
		{name: "ignore", source: "{do: ignore, on: nobody}", wantKind: stepkind.KindIgnore, wantNil: true},
		{name: "quit stop", source: "{do: quit-stop, message: LATE}", wantKind: stepkind.KindQuitStop},
		{name: "unknown kind", source: "{do: dance}", wantErr: stepkind.ErrUnknownKind},
		{name: "missing do", source: "{text: hi}", wantErr: contract.ErrMissingField},
		{name: "not a mapping", source: "[a]", wantErr: sequence.ErrNotMapping},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step sequence.Step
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
			var step sequence.Step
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
		{name: "text without text", source: "{do: text}", wantErr: contract.ErrMissingField},
		{name: "nested step", source: "{do: subagent, steps: [{do: tool}]}", wantErr: contract.ErrMissingField},
		{name: "negative sleep", source: "{do: sleep, ms: -1}", wantErr: contract.ErrNegativeCount},
		{name: "valid tool", source: "{do: tool, name: Read}"},
		{name: "conflicting receipt", source: "{do: receipt, blank: true, none: true}", wantErr: progress.ErrConflictingReceipt},
		{name: "draft without text", source: "{do: draft}", wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step sequence.Step
			require.NoError(t, yaml.Unmarshal([]byte(tc.source), &step))
			require.ErrorIs(t, step.Validate(), tc.wantErr)
		})
	}
}

func TestStepAppliesToItsPrompt(t *testing.T) {
	tests := []struct {
		name   string
		source string
		prompt string
		want   bool
	}{
		{name: "no condition", source: "{do: sleep}", prompt: "anything", want: true},
		{name: "the prompt holds the text", source: "{do: sleep, on: ten}", prompt: "count to ten", want: true},
		{name: "the prompt lacks the text", source: "{do: sleep, on: ten}", prompt: "say hi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step sequence.Step
			require.NoError(t, yaml.Unmarshal([]byte(tc.source), &step))
			require.Equal(t, tc.want, step.AppliesTo(tc.prompt))
		})
	}
}
