package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
)

func TestTurnAsk(t *testing.T) {
	tests := []struct {
		name      string
		steps     string
		wantCalls int
		check     func(*testing.T, []map[string]any, string)
	}{
		{
			name:      "a tool permission",
			steps:     "steps:\n  - {do: ask, message: Run it, tool_name: Bash, tool_target: rm -rf x, suggestions: [{type: addRules}]}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				screen string,
			) {
				t.Helper()
				require.Equal(t, "Bash", requests[0]["tool_name"])
				require.Equal(t, map[string]any{"command": "rm -rf x"}, requests[0]["tool_input"])
				require.Len(t, requests[0]["permission_suggestions"], 1)
				require.Contains(t, screen, "? Run it (answer in Crowbar)")
				require.Contains(t, screen, "answered: allowed")
			},
		},
		{
			name:      "an edit permission names the file",
			steps:     "steps:\n  - {do: ask, tool_name: Edit, tool_target: src/a.ts}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, map[string]any{"file_path": "src/a.ts"}, requests[0]["tool_input"])
			},
		},
		{
			name:      "questions become the ask-user tool",
			steps:     "steps:\n  - {do: ask, message: Pick, questions: [{question: 'Which one'}]}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, "AskUserQuestion", requests[0]["tool_name"])
				require.Len(t, dig(t, requests[0], "tool_input", "questions"), 1)
			},
		},
		{
			name:      "an mcp tool carries its server",
			steps:     "steps:\n  - {do: ask, tool_name: shout, mcp_server: echo}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, "mcp__echo__shout", requests[0]["tool_name"])
				require.Equal(t, map[string]any{"name": "echo", "source": "dynamic"}, requests[0]["mcp_server"])
			},
		},
		{
			name:      "parallel asks are told apart",
			steps:     "steps:\n  - {do: ask, message: Allow, tool_name: Bash, parallel: 3}\n",
			wantCalls: 3,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				var labels []string
				for _, request := range requests {
					labels = append(labels, words(t, dig(t, request, "tool_input", "description")))
				}
				require.ElementsMatch(t, []string{"Allow (1)", "Allow (2)", "Allow (3)"}, labels)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			requests := h.named("PermissionRequest")
			require.Len(t, requests, tc.wantCalls)
			tc.check(t, requests, h.out.String())
		})
	}
}

func TestTurnAskReportsADeniedAnswer(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: ask, tool_name: Bash}\n", nil, "")
	h.queueReply("permission", `{"hookSpecificOutput":{"decision":{"behavior":"deny"}}}`)
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Contains(t, h.out.String(), "answered: denied")
}

func TestTurnElicit(t *testing.T) {
	tests := []struct {
		name     string
		steps    string
		wantMode string
	}{
		{name: "form by default", steps: "steps:\n  - {do: elicit, message: Pick one, mcp_server: srv, schema: {type: object}}\n", wantMode: "form"},
		{name: "given mode", steps: "steps:\n  - {do: elicit, message: Open, mode: url}\n", wantMode: "url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			request := h.named("Elicitation")[0]
			require.Equal(t, tc.wantMode, request["mode"])
			require.NotEmpty(t, request["message"])
		})
	}
}

func TestAskCall(t *testing.T) {
	tests := []struct {
		name string
		ask  inquiry.Ask
		want string
	}{
		{name: "defaults to a shell command", ask: inquiry.Ask{}, want: "Bash"},
		{name: "named tool", ask: inquiry.Ask{ToolName: "Write"}, want: "Write"},
		{name: "already qualified mcp name", ask: inquiry.Ask{ToolName: "mcp__a__b", MCPServer: "a"}, want: "mcp__a__b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, askCall(tc.ask, Scope{}, "").Name)
		})
	}
}
