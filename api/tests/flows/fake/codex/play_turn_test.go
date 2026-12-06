package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnKeepsTheOrderTheScriptWrote(t *testing.T) {
	r := start(t, "steps: [{do: text, text: BEFORE-TOOL}, {do: tool, name: Bash, kind: execute, target: ORDER-CHECK}, {do: text, text: AFTER-TOOL}]\n")
	r.begin()
	messages := r.turn("speak, work, speak")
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
	}, trace(messages))
	require.Equal(t, "AFTER-TOOL", at(completion(messages), "items", 0, "text"))
}

func TestTurnEchoesThePromptIntoTheUserMessage(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	messages := r.turn("speak, work, speak")
	user := items(messages, "item/started", "userMessage")[0]
	require.Equal(t, "speak, work, speak", at(user, "content", 0, "text"))
	requireShape(t, "user message", user, fixtureParams(t, "item_started.json")["item"])
}

func TestTurnClosesWithAnIdleThreadBeforeItsCompletion(t *testing.T) {
	r := start(t, "steps: [{do: text, text: ok}]\n")
	r.begin()
	messages := r.turn("go")
	names := trace(messages)
	require.Equal(t, []string{"thread/status/changed", "turn/completed"}, names[len(names)-2:])
	require.Equal(t, map[string]any{"type": "idle"}, find(messages, "thread/status/changed").Params["status"])
	requireShape(t, "completed", find(messages, "turn/completed").Params, fixtureParams(t, "turn_completed.json"))
}

func TestTurnFailureKeepsTheRecordedWireShape(t *testing.T) {
	r := start(t, "steps: [{do: fail, reason: unauthorized, kind: '401'}]\n")
	r.begin()
	requireShape(t, "failed", find(r.turn("go"), "turn/completed").Params, fixtureParams(t, "turn_completed.failed.unauthorized.json"))
}

func TestTurnsRunOneAfterAnother(t *testing.T) {
	r := start(t, "steps: [{do: echo}]\n")
	r.begin()
	first := r.turn("one")
	second := r.turn("two")
	require.Equal(t, "one", at(completion(first), "items", 0, "text"))
	require.Equal(t, "two", at(completion(second), "items", 0, "text"))
	require.NotEqual(t, completion(first)["id"], completion(second)["id"])
}
