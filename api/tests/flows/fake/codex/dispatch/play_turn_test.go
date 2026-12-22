package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestTurnKeepsTheOrderTheScriptWrote(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: BEFORE-TOOL}, {do: tool, name: Bash, kind: execute, target: ORDER-CHECK}, {do: text, text: AFTER-TOOL}]\n")
	r.Begin()
	messages := r.Turn("speak, work, speak")
	require.Equal(t, []string{
		"turn/started",
		"item/started:userMessage",
		"item/completed:userMessage",
		"item/started:agentMessage",
		"item/agentMessage/delta",
		"item/completed:agentMessage",
		"item/started:commandExecution",
		"item/completed:commandExecution",
		"item/started:agentMessage",
		"item/agentMessage/delta",
		"item/completed:agentMessage",
		"thread/status/changed",
		"turn/completed",
	}, testkit.Trace(messages))
	require.Equal(t, "AFTER-TOOL", shape.At(testkit.Completion(messages), "items", 0, "text"))
}

func TestTurnEchoesThePromptIntoTheUserMessage(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	messages := r.Turn("speak, work, speak")
	user := testkit.Items(messages, "item/started", "userMessage")[0]
	require.Equal(t, "speak, work, speak", shape.At(user, "content", 0, "text"))
	shape.RequireShape(t, "user message", user, shape.FixtureParams(t, "item_started.json")["item"])
}

func TestTurnClosesWithAnIdleThreadBeforeItsCompletion(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	messages := r.Turn("go")
	names := testkit.Trace(messages)
	require.Equal(t, []string{"thread/status/changed", "turn/completed"}, names[len(names)-2:])
	require.Equal(t, map[string]any{"type": "idle"}, testkit.Find(messages, "thread/status/changed").Params["status"])
	shape.RequireShape(t, "completed", testkit.Find(messages, "turn/completed").Params, shape.FixtureParams(t, "turn_completed.json"))
}

func TestTurnFailureKeepsTheRecordedWireShape(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: fail, reason: unauthorized, kind: '401'}]\n")
	r.Begin()
	shape.RequireShape(t, "failed", testkit.Find(r.Turn("go"), "turn/completed").Params, shape.FixtureParams(t, "turn_completed.failed.unauthorized.json"))
}

func TestTurnsRunOneAfterAnother(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: echo}]\n")
	r.Begin()
	first := r.Turn("one")
	second := r.Turn("two")
	require.Equal(t, "one", shape.At(testkit.Completion(first), "items", 0, "text"))
	require.Equal(t, "two", shape.At(testkit.Completion(second), "items", 0, "text"))
	require.NotEqual(t, testkit.Completion(first)["id"], testkit.Completion(second)["id"])
}

func TestTurnPlaysOnlyTheStepsItsPromptSelects(t *testing.T) {
	cases := []struct {
		name   string
		prompt string
		want   []string
	}{
		{name: "a prompt without the cue", prompt: "go", want: []string{"ALWAYS", "NESTED"}},
		{name: "a prompt with the cue", prompt: "hold on", want: []string{"ALWAYS", "HELD", "NESTED", "NESTED-HELD"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, "steps: [{do: text, text: ALWAYS}, {do: text, text: HELD, on: hold}, "+
				"{do: subagent, id: kid, steps: [{do: text, text: NESTED}, {do: text, text: NESTED-HELD, on: hold}]}]\n")
			r.Begin()

			messages := r.Turn(tc.prompt)

			require.Equal(t, tc.want, said(messages))
		})
	}
}

func said(
	messages []testkit.Message,
) (
	texts []string,
) {
	for _, item := range testkit.Items(messages, "item/completed", "agentMessage") {
		texts = append(texts, testkit.Text(item["text"]))
	}
	return texts
}
