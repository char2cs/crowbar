package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTurnToolOutcomes(t *testing.T) {
	denyTool := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny"}}`
	denyAsk := `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"deny"}}}`
	tests := []struct {
		name       string
		steps      string
		replies    map[string]string
		wantEvents []string
		check      func(*testing.T, *harness)
	}{
		{
			name:       "completes with the default result and pause",
			steps:      "steps:\n  - {do: tool, name: Read, kind: read, target: src/a.ts, id: t1}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				pre, post := h.named("PreToolUse")[0], h.named("PostToolUse")[0]
				require.Equal(t, map[string]any{"file_path": "src/a.ts"}, pre["tool_input"])
				require.Equal(t, "t1", post["tool_use_id"])
				require.Equal(t, "ok", post["tool_response"])
				require.Equal(t, 40, number(t, post["duration_ms"]))
			},
		},
		{
			name:       "fail reports a tool failure",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: fail, error: timeout, ms: 9}\n",
			wantEvents: []string{"PreToolUse", "PostToolUseFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				failure := h.named("PostToolUseFailure")[0]
				require.Equal(t, "timeout", failure["error"])
				require.Equal(t, false, failure["is_interrupt"])
				require.Equal(t, 9, number(t, failure["duration_ms"]))
			},
		},
		{
			name:       "interrupted is a failure flagged as an interrupt",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: interrupted}\n",
			wantEvents: []string{"PreToolUse", "PostToolUseFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, true, h.named("PostToolUseFailure")[0]["is_interrupt"])
				require.Equal(t, "failed", h.named("PostToolUseFailure")[0]["error"])
			},
		},
		{
			name:       "open never finishes",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: open}\n",
			wantEvents: []string{"PreToolUse"},
		},
		{
			name:       "a tool refused before it runs",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: a.txt, edit_after: x}\n",
			replies:    map[string]string{"tool_pre": denyTool},
			wantEvents: []string{"PreToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.NoFileExists(t, filepath.Join(h.cwd, "a.txt"))
				require.Contains(t, h.out.String(), "denied before running")
			},
		},
		{
			name:       "a tool whose permission is denied",
			steps:      "steps:\n  - do: tool\n    name: Edit\n    kind: edit\n    target: a.txt\n    ask: {message: Allow edit}\n",
			replies:    map[string]string{"permission": denyAsk},
			wantEvents: []string{"PreToolUse", "PermissionRequest"},
		},
		{
			name:       "a tool whose permission is granted runs",
			steps:      "steps:\n  - do: tool\n    name: Edit\n    kind: edit\n    target: a.txt\n    ask: {message: Allow edit}\n",
			wantEvents: []string{"PreToolUse", "PermissionRequest", "PostToolUse"},
		},
		{
			name:       "an mcp tool is named after its server",
			steps:      "steps:\n  - {do: tool, name: shout, mcp_server: echo, mcp_tool: shout, input: {text: hi}}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				pre := h.named("PreToolUse")[0]
				require.Equal(t, "mcp__echo__shout", pre["tool_name"])
				require.Equal(t, map[string]any{"name": "echo", "source": "dynamic"}, pre["mcp_server"])
			},
		},
		{
			name:       "an edit creates the file it names",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: docs/README.md, edit_after: hello}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				written, err := os.ReadFile(filepath.Join(h.cwd, "docs", "README.md"))
				require.NoError(t, err)
				require.Equal(t, "hello", string(written))
				require.Equal(t, "hello", dig(t, h.named("PreToolUse")[0], "tool_input", "content"))
			},
		},
		{
			name:       "an edit with a before text rewrites nothing on disk",
			steps:      "steps:\n  - {do: tool, name: Edit, kind: edit, target: a.txt, edit_before: a, edit_after: b}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.NoFileExists(t, filepath.Join(h.cwd, "a.txt"))
				input := h.named("PreToolUse")[0]
				require.Equal(t, "a", dig(t, input, "tool_input", "old_string"))
				require.Equal(t, "b", dig(t, input, "tool_input", "new_string"))
			},
		},
		{
			name:       "generated output",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: build, output_lines: 2, output_stream: streaming}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				post := h.named("PostToolUse")[0]
				require.Equal(t, "[00001] build step 1 of 2: ok\n[00002] build step 2 of 2: ok\n", dig(t, post, "tool_response", "stdout"))
				require.Contains(t, h.out.String(), "streaming")
			},
		},
		{
			name:       "generated patch",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: big.txt, patch_lines: 3}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				post := h.named("PostToolUse")[0]
				require.Equal(t, 3, number(t, dig(t, post, "tool_response", "structuredPatch", "0", "newLines")))
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			h.queueReplies(tc.replies)
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Equal(t, tc.wantEvents, betweenTurn(h.events()))
			verify(t, h, tc.check)
		})
	}
}

func TestTurnToolTracksBackgroundTasksForTheStopHook(t *testing.T) {
	steps := `steps:
  - {do: tool, name: Bash, kind: execute, target: sleep 25, spawns_shell: sh1, title: Background sleep}
  - {do: tool, name: Monitor, kind: execute, target: tail, spawns_shell: mon1}
  - {do: tool, name: Task, kind: subagent, spawns_scope: sub1, title: Survey}
  - {do: tool, name: TaskStop, kind: meta, stops_shell: sh1}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	stop := h.named("Stop")[0]
	require.Len(t, dig(t, stop, "background_tasks"), 2)
	require.Equal(t, "mon1", dig(t, stop, "background_tasks", "0", "id"))
	require.Equal(t, "monitor", dig(t, stop, "background_tasks", "0", "type"))
	require.Equal(t, "sub1", dig(t, stop, "background_tasks", "1", "id"))
	require.Equal(t, "subagent", dig(t, stop, "background_tasks", "1", "type"))
	responses := h.named("PostToolUse")
	require.Equal(t, "sh1", dig(t, responses[0], "tool_response", "backgroundTaskId"))
	require.Equal(t, "mon1", dig(t, responses[1], "tool_response", "taskId"))
	require.Equal(t, "sub1", dig(t, responses[2], "tool_response", "agentId"))
	require.Equal(t, "sh1", dig(t, responses[3], "tool_input", "task_id"))
}

func (h *harness) queueReplies(
	replies map[string]string,
) {
	for route, reply := range replies {
		h.queueReply(route, reply)
	}
}

func verify(
	t *testing.T,
	h *harness,
	check func(*testing.T, *harness),
) {
	t.Helper()
	if check != nil {
		check(t, h)
	}
}

func betweenTurn(
	events []string,
) (
	between []string,
) {
	for _, event := range events {
		if !slices.Contains([]string{"SessionStart", "UserPromptSubmit", "Stop"}, event) {
			between = append(between, event)
		}
	}
	return between
}

func TestTurnReleaseDropsBackgroundTasksWithoutAHook(t *testing.T) {
	steps := `steps:
  - {do: tool, name: Bash, kind: execute, target: one, spawns_shell: sh1}
  - {do: tool, name: Bash, kind: execute, target: two, spawns_shell: sh2}
  - {do: release, shells: [sh1]}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Len(t, h.named("PostToolUse"), 2)
	stop := h.named("Stop")[0]
	require.Len(t, dig(t, stop, "background_tasks"), 1)
	require.Equal(t, "sh2", dig(t, stop, "background_tasks", "0", "id"))
}
