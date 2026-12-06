package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestToolName(t *testing.T) {
	tests := []struct {
		name   string
		action script.Tool
		want   string
	}{
		{name: "builtin", action: script.Tool{Name: "Read"}, want: "Read"},
		{name: "mcp tool", action: script.Tool{Name: "x", ToolMCP: script.ToolMCP{MCPServer: "crw_git", MCPTool: "branch_out"}}, want: "mcp__crw_git__branch_out"},
		{name: "mcp without tool name", action: script.Tool{Name: "shout", ToolMCP: script.ToolMCP{MCPServer: "echo"}}, want: "mcp__echo__shout"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolName(tc.action))
		})
	}
}

func TestToolInput(t *testing.T) {
	tests := []struct {
		name   string
		action script.Tool
		want   Payload
	}{
		{name: "empty", action: script.Tool{}, want: Payload{}},
		{name: "search target", action: script.Tool{Kind: "search", Target: "round"}, want: Payload{"pattern": "round"}},
		{name: "fetch target", action: script.Tool{Kind: "fetch", Target: "http://x"}, want: Payload{"url": "http://x"}},
		{name: "unknown kind keeps the target out", action: script.Tool{Kind: "meta", Target: "t"}, want: Payload{}},
		{
			name:   "given input wins over the target",
			action: script.Tool{Kind: "read", Target: "a", Input: map[string]any{"file_path": "b"}, Title: "Read b"},
			want:   Payload{"file_path": "b", "description": "Read b"},
		},
		{
			name:   "edit with before and after",
			action: script.Tool{Kind: "edit", Target: "f", ToolEdit: script.ToolEdit{EditBefore: "1", EditAfter: "2"}},
			want:   Payload{"file_path": "f", "old_string": "1", "new_string": "2"},
		},
		{
			name:   "edit without before is a full write",
			action: script.Tool{Kind: "edit", Target: "f", ToolEdit: script.ToolEdit{EditAfter: "2"}},
			want:   Payload{"file_path": "f", "content": "2"},
		},
		{
			name:   "stopping a shell names the task",
			action: script.Tool{ToolShell: script.ToolShell{StopsShell: "sh1"}},
			want:   Payload{"task_id": "sh1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolInput(tc.action))
		})
	}
}

func TestToolOutput(t *testing.T) {
	tests := []struct {
		name   string
		action script.Tool
		want   string
	}{
		{name: "none", action: script.Tool{}, want: ""},
		{name: "given", action: script.Tool{ToolOutcome: script.ToolOutcome{Output: "hi"}}, want: "hi"},
		{name: "given wins over lines", action: script.Tool{ToolOutcome: script.ToolOutcome{Output: "hi", OutputLines: 2}}, want: "hi"},
		{name: "generated", action: script.Tool{ToolOutcome: script.ToolOutcome{OutputLines: 1}}, want: "[00001] build step 1 of 1: ok\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolOutput(tc.action))
		})
	}
}

func TestToolPatch(t *testing.T) {
	tests := []struct {
		name   string
		action script.Tool
		want   []Payload
	}{
		{name: "none", action: script.Tool{}},
		{
			name:   "given",
			action: script.Tool{ToolEdit: script.ToolEdit{Patch: "+a\n+b\n"}},
			want:   []Payload{{"oldStart": 0, "oldLines": 0, "newStart": 1, "newLines": 2, "lines": []string{"+a", "+b"}}},
		},
		{
			name:   "generated",
			action: script.Tool{ToolEdit: script.ToolEdit{PatchLines: 1}},
			want:   []Payload{{"oldStart": 0, "oldLines": 0, "newStart": 1, "newLines": 1, "lines": []string{"+generated line 1 of 1"}}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolPatch(tc.action))
		})
	}
}

func TestToolResponse(t *testing.T) {
	tests := []struct {
		name   string
		action script.Tool
		output string
		want   any
	}{
		{name: "default", action: script.Tool{}, want: "ok"},
		{name: "given result", action: script.Tool{ToolOutcome: script.ToolOutcome{Result: "5 files"}}, want: "5 files"},
		{name: "scope spawn", action: script.Tool{SpawnsScope: "s"}, want: Payload{"agentId": "s", "status": "async_launched"}},
		{
			name:   "shell output",
			action: script.Tool{Kind: "execute"},
			output: "x",
			want:   Payload{"stdout": "x", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": false},
		},
		{
			name:   "monitor spawn",
			action: script.Tool{Name: "Monitor", ToolShell: script.ToolShell{SpawnsShell: "m"}},
			want:   Payload{"stdout": "", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": true, "taskId": "m"},
		},
		{
			name:   "stopped shell",
			action: script.Tool{ToolShell: script.ToolShell{StopsShell: "m"}},
			want:   Payload{"stdout": "", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": true, "task_id": "m"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toolResponse(tc.action, tc.output))
		})
	}
}
