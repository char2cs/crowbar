package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnMCP(t *testing.T) {
	tests := []struct {
		name       string
		tool       string
		show       string
		wantServer string
		wantTool   string
		wantText   bool
	}{
		{name: "explicit server", tool: "crw_git/branch_out", wantServer: "crw_git", wantTool: "branch_out", wantText: true},
		{name: "owner is looked up", tool: "branch_out", wantServer: "crw_git", wantTool: "branch_out", wantText: true},
		{name: "hidden result", tool: "crw_git/branch_out", show: ", show: false", wantServer: "crw_git", wantTool: "branch_out"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, server := newMCPFake(t, replyJSON, "branch_out")
			steps := "steps:\n  - {do: mcp, tool: " + tc.tool + ", args: {base: main}" + tc.show + "}\n"
			h := newHarness(t, steps, MCPConfig{"crw_git": {URL: server.URL, Headers: map[string]string{"Authorization": "Bearer tok"}}}, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			pre, post := h.named("PreToolUse")[0], h.named("PostToolUse")[0]
			require.Equal(t, "mcp__"+tc.wantServer+"__"+tc.wantTool, pre["tool_name"])
			require.Equal(t, map[string]any{"name": tc.wantServer, "source": "dynamic"}, pre["mcp_server"])
			require.Equal(t, map[string]any{"base": "main"}, pre["tool_input"])
			require.Contains(t, words(t, dig(t, post, "tool_response", "content", "0", "text")), "done")
			require.Equal(t, []map[string]any{{"base": "main"}}, fake.args)
			require.Equal(t, tc.wantText, len(h.named("MessageDisplay")) > 0)
		})
	}
}

func TestTurnMCPReportsAFailure(t *testing.T) {
	tests := []struct {
		name    string
		servers MCPConfig
		tool    string
	}{
		{name: "no server offers the tool", servers: MCPConfig{}, tool: "missing"},
		{name: "unknown explicit server", servers: MCPConfig{}, tool: "nope/branch_out"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: mcp, tool: "+tc.tool+"}\n", tc.servers, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Len(t, h.named("PostToolUseFailure"), 1)
			require.Contains(t, h.out.String(), "answered")
		})
	}
}

func TestSplitMCPTool(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantServer string
		wantTool   string
	}{
		{name: "bare", input: "get_review_scope", wantTool: "get_review_scope"},
		{name: "qualified", input: "crw_git/get_review_scope", wantServer: "crw_git", wantTool: "get_review_scope"},
		{name: "claude prefixed", input: "mcp__crowbar__set_chat_title", wantServer: "crowbar", wantTool: "set_chat_title"},
		{name: "claude prefixed without a server", input: "mcp__set_chat_title", wantTool: "set_chat_title"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, tool := splitMCPTool(tc.input)
			require.Equal(t, tc.wantServer, server)
			require.Equal(t, tc.wantTool, tool)
		})
	}
}
