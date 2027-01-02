package toolcall_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/toolcall"

	"github.com/stretchr/testify/require"
)

func TestMCPTargetAndAnswer(t *testing.T) {
	tests := []struct {
		name       string
		tool       string
		wantServer string
		wantTool   string
	}{
		{name: "bare", tool: "branch_out", wantTool: "branch_out"},
		{name: "qualified", tool: "crw_git/branch_out", wantServer: "crw_git", wantTool: "branch_out"},
		{name: "prefixed", tool: "mcp__crw__list_folders", wantServer: "crw", wantTool: "list_folders"},
		{name: "prefix without a server", tool: "mcp__list_folders", wantTool: "list_folders"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, tool := toolcall.MCP{Tool: tc.tool}.Target()

			require.Equal(t, tc.wantServer, server)
			require.Equal(t, tc.wantTool, tool)
		})
	}
	require.Equal(t, "`x` answered:\n\n```json\n{}\n```", toolcall.MCP{Tool: "x"}.Answer("{}"))
	require.Less(t, len(toolcall.MCP{Tool: "x"}.Answer(strings.Repeat("a", 5000))), 2100)
}

func TestMCP(t *testing.T) {
	hidden := false
	tests := []struct {
		name      string
		call      toolcall.MCP
		wantShown bool
		wantErr   error
	}{
		{name: "default", call: toolcall.MCP{Tool: "browser_open"}, wantShown: true},
		{name: "hidden", call: toolcall.MCP{Tool: "browser_open", Show: &hidden}},
		{name: "no tool", call: toolcall.MCP{}, wantShown: true, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantShown, tc.call.Shown())
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}
