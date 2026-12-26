package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestReadingHelpers(t *testing.T) {
	event := map[string]any{"type": "message.delta", "payload": map[string]any{"text": "hi"}}
	tests := []struct {
		name string
		got  any
		want any
	}{
		{name: "kinds", got: testkit.Kinds([]map[string]any{event, event}), want: []string{"message.delta", "message.delta"}},
		{name: "payload", got: testkit.PayloadOf(event), want: map[string]any{"text": "hi"}},
		{name: "object of a map", got: testkit.Object(map[string]any{"a": 1}), want: map[string]any{"a": 1}},
		{name: "object of a string", got: testkit.Object("x"), want: map[string]any(nil)},
		{name: "text of a string", got: testkit.Text("x"), want: "x"},
		{name: "text of a number", got: testkit.Text(1), want: ""},
		{name: "error of a failure", got: testkit.ErrorOf(map[string]any{"error": map[string]any{"code": 1}}), want: map[string]any{"code": 1}},
		{name: "editor without servers", got: testkit.Editor(), want: map[string]any{"mcp_servers": []map[string]any{}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.got)
		})
	}
}

func TestEditorListsEveryServer(t *testing.T) {
	servers, ok := testkit.Editor("crw", "crw_git")["mcp_servers"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, servers, 2)
	require.Equal(t, "crw_git", servers[1]["name"])
}

func TestRequireFields(t *testing.T) {
	testkit.RequireFields(t, map[string]any{"a": 1, "b": 2}, map[string]any{"a": 1})
}

func TestRunScriptReturnsTheTurnFrames(t *testing.T) {
	_, events := testkit.RunScript(t, testkit.BasicScript, "go")
	require.Equal(t, []string{"message.start", "agent.step", "message.delta", "message.complete"}, testkit.Kinds(events))
}

func TestRequireSessionLost(t *testing.T) {
	testkit.RequireSessionLost(t, map[string]any{"error": map[string]any{"code": 4001, "message": "acp_mcp_policy_conflict"}})
}
