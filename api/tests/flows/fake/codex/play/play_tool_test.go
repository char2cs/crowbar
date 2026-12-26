package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestPlayToolEnds(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		decision   string
		wantTrace  []string
		wantStatus string
		wantExit   any
	}{
		{
			name:       "completes",
			source:     "steps: [{do: tool, name: Bash, target: ls, output: files, exit_code: 0}]\n",
			wantTrace:  []string{"item/started:commandExecution", "item/completed:commandExecution"},
			wantStatus: "completed",
			wantExit:   float64(0),
		},
		{
			name:       "fails",
			source:     "steps: [{do: tool, name: Bash, target: ls, status: fail, error: boom}]\n",
			wantTrace:  []string{"item/started:commandExecution", "item/completed:commandExecution"},
			wantStatus: "failed",
			wantExit:   float64(1),
		},
		{
			name:       "left open",
			source:     "steps: [{do: tool, name: Bash, target: ls, status: open}]\n",
			wantTrace:  []string{"item/started:commandExecution"},
			wantStatus: "inProgress",
		},
		{
			name:       "approved",
			source:     "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n",
			decision:   "accept",
			wantTrace:  []string{"item/started:commandExecution", "item/commandExecution/requestApproval", "item/completed:commandExecution"},
			wantStatus: "completed",
			wantExit:   float64(0),
		},
		{
			name:       "declined",
			source:     "steps: [{do: tool, name: Bash, target: ls, ask: {message: run}}]\n",
			decision:   "decline",
			wantTrace:  []string{"item/started:commandExecution", "item/commandExecution/requestApproval", "item/completed:commandExecution"},
			wantStatus: "declined",
		},
		{
			name:       "file change approval",
			source:     "steps: [{do: tool, name: Edit, kind: edit, target: a.go, patch: p, ask: {message: edit}}]\n",
			decision:   "decline",
			wantTrace:  []string{"item/started:fileChange", "item/fileChange/requestApproval", "item/completed:fileChange"},
			wantStatus: "declined",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Decision = tc.decision
			r.Begin()
			messages := r.Turn("go")
			require.Equal(t, tc.wantTrace, testkit.PlayedItems(messages))
			last := testkit.LastItem(messages)
			require.Equal(t, tc.wantStatus, last["status"])
			require.Equal(t, tc.wantExit, last["exitCode"])
		})
	}
}

func TestPlayToolStreamsOutputBeforeItCloses(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: tool, name: Bash, output_stream: \"line one\\nline two\\n\", ms: 40, output_lines: 2}]\n")
	r.Begin()
	messages := r.Turn("go")
	require.Equal(t, []string{"item/started:commandExecution", "item/commandExecution/outputDelta", "item/completed:commandExecution"}, testkit.PlayedItems(messages))
	require.Equal(t, "line one\nline two\n", testkit.Find(messages, "item/commandExecution/outputDelta").Params["delta"])
	require.Equal(t, "[00001] build step 1 of 2: ok\n[00002] build step 2 of 2: ok\n", testkit.LastItem(messages)["aggregatedOutput"])
	require.Equal(t, []int{40}, r.Pauses.Recorded()[1:])
}

func TestPlayToolApprovalOffersTheSuggestions(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: tool, name: Bash, target: make, ask: {message: deploy, suggestions: [{type: setMode, mode: trusted}]}}]\n")
	r.Begin()
	request := testkit.Find(r.Turn("go"), "item/commandExecution/requestApproval")
	require.Equal(t, "deploy", request.Params["reason"])
	require.Equal(t, "make", request.Params["command"])
	require.Equal(t, []any{"accept", map[string]any{"type": "setMode", "mode": "trusted"}, "cancel"}, request.Params["availableDecisions"])
}
