package play_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func TestPlayAsk(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		decision     string
		wantReasons  []string
		wantStatuses []string
	}{
		{
			name:         "one approval accepted",
			source:       "steps: [{do: ask, message: Bash, tool_name: Bash, tool_target: make deploy}]\n",
			decision:     "accept",
			wantReasons:  []string{"Bash"},
			wantStatuses: []string{"completed"},
		},
		{
			name:         "one approval declined",
			source:       "steps: [{do: ask, message: Bash, tool_name: Bash, tool_target: make deploy}]\n",
			decision:     "decline",
			wantReasons:  []string{"Bash"},
			wantStatuses: []string{"declined"},
		},
		{
			name:         "three pending at once",
			source:       "steps: [{do: ask, parallel: 3, message: Bash, tool_name: Bash, tool_target: make}]\n",
			decision:     "accept",
			wantReasons:  []string{"Bash (1)", "Bash (2)", "Bash (3)"},
			wantStatuses: []string{"completed", "completed", "completed"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Decision = tc.decision
			r.Begin()
			messages := r.Turn("go")
			require.Equal(t, tc.wantReasons, approvalReasons(messages))
			require.Equal(t, tc.wantStatuses, completedStatuses(messages))
		})
	}
}

func TestPlayAskNamesTheMCPServer(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: ask, message: Allow, tool_name: search, mcp_server: docs}]\n")
	r.Begin()
	messages := r.Turn("go")
	require.Len(t, testkit.Items(messages, "item/started", "mcpToolCall"), 1)
	require.Equal(t, "docs", testkit.Items(messages, "item/started", "mcpToolCall")[0]["server"])
}

func TestPlayElicit(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantMode string
	}{
		{name: "form by default", source: "steps: [{do: elicit, message: Details, mcp_server: docs, schema: {type: object}}]\n", wantMode: "form"},
		{name: "named mode", source: "steps: [{do: elicit, message: Open, mcp_server: docs, mode: url}]\n", wantMode: "url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			request := testkit.Find(messages, "mcpServer/elicitation/request")
			require.Equal(t, tc.wantMode, request.Params["mode"])
			require.Equal(t, "docs", request.Params["serverName"])
			require.Equal(t, r.Thread, request.Params["threadId"])
			require.Equal(t, "completed", testkit.Completion(messages)["status"])
		})
	}
}

func approvalReasons(
	messages []testkit.Message,
) (
	reasons []string,
) {
	for _, received := range messages {
		if received.Method == "item/commandExecution/requestApproval" {
			reasons = append(reasons, testkit.Text(received.Params["reason"]))
		}
	}
	sort.Strings(reasons)
	return reasons
}

func completedStatuses(
	messages []testkit.Message,
) (
	statuses []string,
) {
	for _, item := range testkit.Items(messages, "item/completed", "commandExecution") {
		statuses = append(statuses, testkit.Text(item["status"]))
	}
	return statuses
}
