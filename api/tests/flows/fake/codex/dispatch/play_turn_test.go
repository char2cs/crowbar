package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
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
	require.Equal(t, "AFTER-TOOL", testkit.At(testkit.Completion(messages), "items", 0, "text"))
}

func TestTurnEchoesThePromptIntoTheUserMessage(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	messages := r.Turn("speak, work, speak")
	user := testkit.Items(messages, "item/started", "userMessage")[0]
	require.Equal(t, "speak, work, speak", testkit.At(user, "content", 0, "text"))
	testkit.RequireShape(t, "user message", user, testkit.FixtureParams(t, "item_started.json")["item"])
}

func TestTurnClosesWithAnIdleThreadBeforeItsCompletion(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: ok}]\n")
	r.Begin()
	messages := r.Turn("go")
	names := testkit.Trace(messages)
	require.Equal(t, []string{"thread/status/changed", "turn/completed"}, names[len(names)-2:])
	require.Equal(t, map[string]any{"type": "idle"}, testkit.Find(messages, "thread/status/changed").Params["status"])
	testkit.RequireShape(t, "completed", testkit.Find(messages, "turn/completed").Params, testkit.FixtureParams(t, "turn_completed.json"))
}

func TestTurnFailureKeepsTheRecordedWireShape(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: fail, reason: unauthorized, kind: '401'}]\n")
	r.Begin()
	testkit.RequireShape(t, "failed", testkit.Find(r.Turn("go"), "turn/completed").Params, testkit.FixtureParams(t, "turn_completed.failed.unauthorized.json"))
}

func TestTurnsRunOneAfterAnother(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: echo}]\n")
	r.Begin()
	first := r.Turn("one")
	second := r.Turn("two")
	require.Equal(t, "one", testkit.At(testkit.Completion(first), "items", 0, "text"))
	require.Equal(t, "two", testkit.At(testkit.Completion(second), "items", 0, "text"))
	require.NotEqual(t, testkit.Completion(first)["id"], testkit.Completion(second)["id"])
}
