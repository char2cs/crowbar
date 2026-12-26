package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"

	"github.com/stretchr/testify/require"
)

const recordedHooksDir = "../../../../../testdata/hooks"

func TestWireFrames(t *testing.T) {
	wire := Wire{SessionID: "s", TranscriptPath: "/t.jsonl", Cwd: "/ws", PromptID: "p", PermissionMode: "default", Effort: "medium"}
	bare := Wire{SessionID: "s", TranscriptPath: "/t.jsonl", Cwd: "/ws"}
	tests := []struct {
		name string
		got  payload.Payload
		want payload.Payload
	}{
		{
			name: "frame",
			got:  wire.Frame("X"),
			want: payload.Payload{"session_id": "s", "transcript_path": "/t.jsonl", "cwd": "/ws", "hook_event_name": "X", "prompt_id": "p"},
		},
		{
			name: "frame without prompt",
			got:  bare.Frame("X"),
			want: payload.Payload{"session_id": "s", "transcript_path": "/t.jsonl", "cwd": "/ws", "hook_event_name": "X"},
		},
		{
			name: "mode frame",
			got:  wire.ModeFrame("X"),
			want: payload.Payload{
				"session_id": "s", "transcript_path": "/t.jsonl", "cwd": "/ws", "hook_event_name": "X", "prompt_id": "p",
				"permission_mode": "default",
			},
		},
		{
			name: "turn frame",
			got:  wire.TurnFrame("X"),
			want: payload.Payload{
				"session_id": "s", "transcript_path": "/t.jsonl", "cwd": "/ws", "hook_event_name": "X", "prompt_id": "p",
				"permission_mode": "default", "effort": payload.Payload{"level": "medium"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.got)
		})
	}
}

func TestWireRebuildsEveryRecordedHook(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(recordedHooksDir, "*", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		t.Run(filepath.Base(filepath.Dir(file))+"/"+filepath.Base(file), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			require.NoError(t, err)
			var recorded map[string]any
			require.NoError(t, json.Unmarshal(raw, &recorded))
			rebuilt, err := json.Marshal(rebuild(t, recorded))
			require.NoError(t, err)
			require.JSONEq(t, string(raw), string(rebuilt))
		})
	}
}

func rebuild(
	t *testing.T,
	recorded map[string]any,
) payload.Payload {
	t.Helper()
	field := func(key string) string {
		value, _ := recorded[key].(string)
		return value
	}
	wire := Wire{
		SessionID: field("session_id"), TranscriptPath: field("transcript_path"), Cwd: field("cwd"),
		PromptID: field("prompt_id"), PermissionMode: field("permission_mode"),
	}
	if effort, ok := recorded["effort"].(map[string]any); ok {
		wire.Effort, _ = effort["level"].(string)
	}
	scope := payload.Scope{AgentID: field("agent_id"), AgentType: field("agent_type")}
	input, _ := recorded["tool_input"].(map[string]any)
	call := payload.ToolCall{ID: field("tool_use_id"), Name: field("tool_name"), Input: input, Scope: scope}
	var tasks []payload.Payload
	listed, _ := recorded["background_tasks"].([]any)
	for _, task := range listed {
		listedTask, _ := task.(map[string]any)
		tasks = append(tasks, payload.Payload(listedTask))
	}
	duration, _ := recorded["duration_ms"].(float64)
	index, _ := recorded["index"].(float64)
	final, _ := recorded["final"].(bool)
	switch field("hook_event_name") {
	case "SessionStart":
		return wire.SessionStart(field("source"), field("model"))
	case "UserPromptSubmit":
		return wire.UserPrompt(field("prompt"))
	case "PreToolUse":
		return wire.PreTool(call)
	case "PostToolUse":
		return wire.PostTool(call, recorded["tool_response"], int(duration))
	case "SubagentStart":
		return wire.SubagentStart(scope)
	case "SubagentStop":
		return wire.SubagentStop(scope, field("last_assistant_message"), tasks)
	case "Stop":
		return wire.Stop(field("last_assistant_message"), tasks)
	case "MessageDisplay":
		if final {
			return messageEnd(wire, field, int(index))
		}
		return messageDelta(wire, field, int(index))
	case "PreCompact":
		return wire.PreCompact(field("trigger"))
	case "PostCompact":
		return wire.PostCompact(field("trigger"), field("compact_summary"))
	case "SessionEnd":
		return wire.SessionEnd(field("reason"))
	}
	t.Fatalf("recorded hook %q has no builder", field("hook_event_name"))
	return nil
}

type wireCase struct {
	name   string
	got    payload.Payload
	event  string
	keys   payload.Payload
	absent []string
}

func assertWire(
	t *testing.T,
	tc wireCase,
) {
	t.Helper()
	require.Equal(t, tc.event, tc.got["hook_event_name"])
	for key, want := range tc.keys {
		require.Equal(t, want, tc.got[key], key)
	}
	for _, key := range tc.absent {
		require.NotContains(t, tc.got, key)
	}
}

func messageEnd(
	wire Wire,
	field func(string) string,
	index int,
) payload.Payload {
	return wire.MessageEnd(field("turn_id"), field("message_id"), index, field("delta"))
}

func messageDelta(
	wire Wire,
	field func(string) string,
	index int,
) payload.Payload {
	return wire.MessageDelta(field("turn_id"), field("message_id"), index, field("delta"))
}
