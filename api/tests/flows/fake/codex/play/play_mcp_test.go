package play_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
	mcpkit "github.com/char2cs/crowbar/api/tests/flows/fake/mcp/testkit"
)

func TestPlayMCPCallsTheInjectedServer(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantStatus string
		wantTrace  []string
	}{
		{
			name:       "shown",
			source:     "steps: [{do: mcp, tool: list_folders}]\n",
			wantStatus: "completed",
			wantTrace:  []string{"item/started:mcpToolCall", "item/completed:mcpToolCall", "item/started:agentMessage"},
		},
		{
			name:       "hidden and qualified",
			source:     "steps: [{do: mcp, tool: crw/list_folders, show: false}]\n",
			wantStatus: "completed",
			wantTrace:  []string{"item/started:mcpToolCall", "item/completed:mcpToolCall"},
		},
		{
			name:       "the server refuses the tool",
			source:     "steps: [{do: mcp, tool: crw/explode, show: false}]\n",
			wantStatus: "failed",
			wantTrace:  []string{"item/started:mcpToolCall", "item/completed:mcpToolCall"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, endpoint := mcpkit.NewMCPFake(t, mcpkit.ReplyJSON, "list_folders")
			r := testkit.StartWithTools(t, tc.source, rpc.MCPConfig{"crw": {URL: endpoint.URL}})
			r.Begin()
			r.StartTurn("go")

			played := r.Collect()

			require.Subset(t, testkit.PlayedItems(played), tc.wantTrace)
			calls := testkit.Items(played, "item/completed", "mcpToolCall")
			require.Len(t, calls, 1)
			require.Equal(t, tc.wantStatus, calls[0]["status"])
			require.Equal(t, "crw", calls[0]["server"])
			require.Contains(t, server.Methods, "tools/call")
			require.NoError(t, r.Finish())
		})
	}
}
