package codex_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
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
			r := start(t, tc.source)
			r.decision = tc.decision
			r.begin()
			messages := r.turn("go")
			require.Equal(t, tc.wantReasons, approvalReasons(messages))
			require.Equal(t, tc.wantStatuses, completedStatuses(messages))
		})
	}
}

func TestPlayAskNamesTheMCPServer(t *testing.T) {
	r := start(t, "steps: [{do: ask, message: Allow, tool_name: search, mcp_server: docs}]\n")
	r.begin()
	messages := r.turn("go")
	require.Len(t, items(messages, "item/started", "mcpToolCall"), 1)
	require.Equal(t, "docs", items(messages, "item/started", "mcpToolCall")[0]["server"])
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
			r := start(t, tc.source)
			r.begin()
			messages := r.turn("go")
			request := find(messages, "mcpServer/elicitation/request")
			require.Equal(t, tc.wantMode, request.Params["mode"])
			require.Equal(t, "docs", request.Params["serverName"])
			require.Equal(t, r.thread, request.Params["threadId"])
			require.Equal(t, "completed", completion(messages)["status"])
		})
	}
}

func approvalReasons(
	messages []message,
) (
	reasons []string,
) {
	for _, received := range messages {
		if received.Method == "item/commandExecution/requestApproval" {
			reasons = append(reasons, text(received.Params["reason"]))
		}
	}
	sort.Strings(reasons)
	return reasons
}

func completedStatuses(
	messages []message,
) (
	statuses []string,
) {
	for _, item := range items(messages, "item/completed", "commandExecution") {
		statuses = append(statuses, text(item["status"]))
	}
	return statuses
}
