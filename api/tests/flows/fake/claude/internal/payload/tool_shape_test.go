package payload

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

func TestToolName(t *testing.T) {
	tests := []struct {
		name   string
		action toolcall.Tool
		want   string
	}{
		{name: "builtin", action: toolcall.Tool{Name: "Read"}, want: "Read"},
		{name: "mcp tool", action: toolcall.Tool{Name: "x", ToolMCP: toolcall.ToolMCP{MCPServer: "crw_git", MCPTool: "branch_out"}}, want: "mcp__crw_git__branch_out"},
		{name: "mcp without tool name", action: toolcall.Tool{Name: "shout", ToolMCP: toolcall.ToolMCP{MCPServer: "echo"}}, want: "mcp__echo__shout"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ToolName(tc.action))
		})
	}
}

func TestToolInput(t *testing.T) {
	tests := []struct {
		name   string
		action toolcall.Tool
		want   Payload
	}{
		{name: "empty", action: toolcall.Tool{}, want: Payload{}},
		{name: "search target", action: toolcall.Tool{Kind: "search", Target: "round"}, want: Payload{"pattern": "round"}},
		{name: "fetch target", action: toolcall.Tool{Kind: "fetch", Target: "http://x"}, want: Payload{"url": "http://x"}},
		{name: "unknown kind keeps the target out", action: toolcall.Tool{Kind: "meta", Target: "t"}, want: Payload{}},
		{
			name:   "given input wins over the target",
			action: toolcall.Tool{Kind: "read", Target: "a", Input: map[string]any{"file_path": "b"}, Title: "Read b"},
			want:   Payload{"file_path": "b", "description": "Read b"},
		},
		{
			name:   "edit with before and after",
			action: toolcall.Tool{Kind: "edit", Target: "f", ToolEdit: toolcall.ToolEdit{EditBefore: "1", EditAfter: "2"}},
			want:   Payload{"file_path": "f", "old_string": "1", "new_string": "2"},
		},
		{
			name:   "edit without before is a full write",
			action: toolcall.Tool{Kind: "edit", Target: "f", ToolEdit: toolcall.ToolEdit{EditAfter: "2"}},
			want:   Payload{"file_path": "f", "content": "2"},
		},
		{
			name:   "stopping a shell names the task",
			action: toolcall.Tool{ToolShell: toolcall.ToolShell{StopsShell: "sh1"}},
			want:   Payload{"task_id": "sh1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ToolInput(tc.action))
		})
	}
}

func TestToolOutput(t *testing.T) {
	tests := []struct {
		name   string
		action toolcall.Tool
		want   string
	}{
		{name: "none", action: toolcall.Tool{}, want: ""},
		{name: "given", action: toolcall.Tool{ToolOutcome: toolcall.ToolOutcome{Output: "hi"}}, want: "hi"},
		{name: "given wins over lines", action: toolcall.Tool{ToolOutcome: toolcall.ToolOutcome{Output: "hi", OutputLines: 2}}, want: "hi"},
		{name: "generated", action: toolcall.Tool{ToolOutcome: toolcall.ToolOutcome{OutputLines: 1}}, want: "[00001] build step 1 of 1: ok\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ToolOutput(tc.action))
		})
	}
}

func TestToolPatch(t *testing.T) {
	tests := []struct {
		name   string
		action toolcall.Tool
		want   []Payload
	}{
		{name: "none", action: toolcall.Tool{}},
		{
			name:   "given",
			action: toolcall.Tool{ToolEdit: toolcall.ToolEdit{Patch: "+a\n+b\n"}},
			want:   []Payload{{"oldStart": 0, "oldLines": 0, "newStart": 1, "newLines": 2, "lines": []string{"+a", "+b"}}},
		},
		{
			name:   "generated",
			action: toolcall.Tool{ToolEdit: toolcall.ToolEdit{PatchLines: 1}},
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
		action toolcall.Tool
		output string
		want   any
	}{
		{name: "default", action: toolcall.Tool{}, want: "ok"},
		{name: "given result", action: toolcall.Tool{ToolOutcome: toolcall.ToolOutcome{Result: "5 files"}}, want: "5 files"},
		{name: "scope spawn", action: toolcall.Tool{SpawnsScope: "s"}, want: Payload{"agentId": "s", "status": "async_launched"}},
		{
			name:   "shell output",
			action: toolcall.Tool{Kind: "execute"},
			output: "x",
			want:   Payload{"stdout": "x", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": false},
		},
		{
			name:   "monitor spawn",
			action: toolcall.Tool{Name: "Monitor", ToolShell: toolcall.ToolShell{SpawnsShell: "m"}},
			want:   Payload{"stdout": "", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": true, "taskId": "m"},
		},
		{
			name:   "stopped shell",
			action: toolcall.Tool{ToolShell: toolcall.ToolShell{StopsShell: "m"}},
			want:   Payload{"stdout": "", "stderr": "", "interrupted": false, "isImage": false, "noOutputExpected": true, "task_id": "m"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ToolResponse(tc.action, tc.output))
		})
	}
}

func TestIdentify(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{name: "tool", prefix: "toolu_"},
		{name: "agent", prefix: "a"},
		{name: "bare", prefix: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, second := Identify(tc.prefix), Identify(tc.prefix)
			require.True(t, strings.HasPrefix(first, tc.prefix))
			require.Len(t, first, len(tc.prefix)+16)
			require.NotEqual(t, first, second)
		})
	}
}
