package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit/shape"
)

func TestToolItemsKeepTheRecordedWireShape(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		itemType    string
		startedFile string
		endedFile   string
	}{
		{
			name:        "command",
			source:      "steps: [{do: tool, name: Bash, kind: read, target: 'cat a', output: x}]\n",
			itemType:    "commandExecution",
			startedFile: "item_started.commandExecution.json",
			endedFile:   "item_completed.commandExecution.json",
		},
		{
			name:        "file change",
			source:      "steps: [{do: tool, name: Edit, kind: edit, target: a.go, edit_before: a, edit_after: b}]\n",
			itemType:    "fileChange",
			startedFile: "item_started.fileChange.json",
			endedFile:   "item_completed.fileChange.json",
		},
		{
			name:        "mcp call",
			source:      "steps: [{do: tool, name: shout, kind: mcp, mcp_server: echo, mcp_tool: shout, input: {text: hi}, result: HI}]\n",
			itemType:    "mcpToolCall",
			startedFile: "item_started.mcpToolCall.json",
			endedFile:   "item_completed.mcpToolCall.json",
		},
		{
			name:        "spawned agent",
			source:      "steps: [{do: tool, name: Task, kind: subagent, title: go, spawns_scope: kid}]\n",
			itemType:    "collabAgentToolCall",
			startedFile: "item_started.collabAgentToolCall.json",
			endedFile:   "item_completed.collabAgentToolCall.json",
		},
		{
			name:        "waited agent",
			source:      "steps: [{do: tool, name: Wait, kind: meta, addresses_scope: kid}]\n",
			itemType:    "collabAgentToolCall",
			startedFile: "item_started.collabAgentToolCall.json",
			endedFile:   "item_completed.collabAgentToolCall.wait.json",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Begin()
			messages := r.Turn("go")
			started := testkit.Items(messages, "item/started", tc.itemType)
			ended := testkit.Items(messages, "item/completed", tc.itemType)
			require.Len(t, started, 1)
			require.Len(t, ended, 1)
			shape.RequireShape(t, "started", started[0], shape.FixtureParams(t, tc.startedFile)["item"])
			shape.RequireShape(t, "completed", ended[0], shape.FixtureParams(t, tc.endedFile)["item"])
		})
	}
}

func TestToolItemFields(t *testing.T) {
	tests := []struct {
		name   string
		source string
		path   []any
		want   any
	}{
		{name: "read action", source: "steps: [{do: tool, name: Read, kind: read, target: a.go}]\n", path: []any{"commandActions", 0, "type"}, want: "read"},
		{name: "command is the target", source: "steps: [{do: tool, name: Read, kind: read, target: a.go}]\n", path: []any{"command"}, want: "a.go"},
		{name: "search action", source: "steps: [{do: tool, name: Grep, kind: search, target: needle}]\n", path: []any{"commandActions", 0, "type"}, want: "search"},
		{name: "other kinds are unknown actions", source: "steps: [{do: tool, name: Bash, kind: execute, target: ls}]\n", path: []any{"commandActions", 0, "type"}, want: "unknown"},
		{name: "shell reference becomes the process id", source: "steps: [{do: tool, name: Bash, spawns_shell: shell-1}]\n", path: []any{"processId"}, want: "shell-1"},
		{name: "command falls back to the tool name", source: "steps: [{do: tool, name: Bash}]\n", path: []any{"command"}, want: "Bash"},
		{
			name:   "generated patch",
			source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt, patch_lines: 2}]\n",
			path:   []any{"changes", 0, "diff"},
			want:   "--- /dev/null\n+++ b/n.txt\n@@ -0,0 +1,2 @@\n+generated line 1 of 2\n+generated line 2 of 2\n",
		},
		{name: "edit before and after", source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt, edit_before: old, edit_after: new}]\n", path: []any{"changes", 0, "diff"}, want: "-old\n+new\n"},
		{name: "file change path", source: "steps: [{do: tool, name: Edit, kind: edit, target: n.txt}]\n", path: []any{"changes", 0, "path"}, want: "n.txt"},
		{name: "web fetch type", source: "steps: [{do: tool, name: WebFetch, kind: fetch, target: 'http://x'}]\n", path: []any{"type"}, want: "webSearch"},
		{name: "web fetch query", source: "steps: [{do: tool, name: WebFetch, kind: fetch, target: 'http://x'}]\n", path: []any{"query"}, want: "http://x"},
		{name: "failed mcp call status", source: "steps: [{do: tool, name: m, kind: mcp, mcp_server: docs, status: fail, error: nope}]\n", path: []any{"status"}, want: "failed"},
		{name: "failed mcp call error", source: "steps: [{do: tool, name: m, kind: mcp, mcp_server: docs, status: fail, error: nope}]\n", path: []any{"error", "message"}, want: "nope"},
		{name: "mcp tool defaults to the name", source: "steps: [{do: tool, name: search, mcp_server: docs}]\n", path: []any{"tool"}, want: "search"},
		{name: "mcp result text", source: "steps: [{do: tool, name: search, mcp_server: docs, result: found}]\n", path: []any{"result", "content", 0, "text"}, want: "found"},
		{name: "declined agent call reads as failed", source: "steps: [{do: tool, name: Task, kind: subagent, ask: {message: go}}]\n", path: []any{"status"}, want: "failed"},
		{name: "spawn receivers appear when it completes", source: "steps: [{do: tool, name: Task, kind: subagent, spawns_scope: kid}]\n", path: []any{"receiverThreadIds", 0}, want: "kid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.Start(t, tc.source)
			r.Decision = "decline"
			r.Begin()
			require.Equal(t, tc.want, shape.At(testkit.LastItem(r.Turn("go")), tc.path...))
		})
	}
}
