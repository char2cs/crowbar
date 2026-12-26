package wire

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"

	"github.com/stretchr/testify/require"
)

func TestWireSessionEvents(t *testing.T) {
	wire := Wire{SessionID: "s", TranscriptPath: "/t", Cwd: "/ws", PromptID: "p", PermissionMode: "default", Effort: "low"}
	tests := []wireCase{
		{name: "start without model", got: wire.SessionStart("startup", ""), event: "SessionStart", keys: payload.Payload{"source": "startup"}},
		{
			name: "start with model", got: wire.SessionStart("resume", "m"), event: "SessionStart",
			keys: payload.Payload{"source": "resume", "model": "m"},
		},
		{name: "end", got: wire.SessionEnd("other"), event: "SessionEnd", keys: payload.Payload{"reason": "other"}},
		{name: "prompt", got: wire.UserPrompt("hi"), event: "UserPromptSubmit", keys: payload.Payload{"prompt": "hi", "permission_mode": "default"}},
		{
			name: "stop", got: wire.Stop("done", []payload.Payload{{"id": "b"}}), event: "Stop",
			keys: payload.Payload{
				"last_assistant_message": "done", "stop_hook_active": false, "session_crons": []any{},
				"background_tasks": []any{payload.Payload{"id": "b"}}, "effort": payload.Payload{"level": "low"},
			},
		},
		{
			name: "stop failure", got: wire.StopFailure("rate_limit", "slow down", "partial"), event: "StopFailure",
			keys: payload.Payload{"error": "rate_limit", "error_details": "slow down", "last_assistant_message": "partial"},
		},
		{name: "stop failure bare", got: wire.StopFailure("boom", "", ""), event: "StopFailure", keys: payload.Payload{"error": "boom"}},
		{name: "pre compact", got: wire.PreCompact("auto"), event: "PreCompact", keys: payload.Payload{"trigger": "auto", "custom_instructions": nil}},
		{name: "post compact", got: wire.PostCompact("auto", "sum"), event: "PostCompact", keys: payload.Payload{"trigger": "auto", "compact_summary": "sum"}},
		{
			name: "message end", got: wire.MessageEnd("t", "m", 2, "x"), event: "MessageDisplay",
			keys: payload.Payload{"turn_id": "t", "message_id": "m", "index": 2, "final": true, "delta": "x"},
		},
		{
			name: "message delta", got: wire.MessageDelta("t", "m", 1, "x"), event: "MessageDisplay",
			keys: payload.Payload{"turn_id": "t", "message_id": "m", "index": 1, "final": false, "delta": "x"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertWire(t, tc)
		})
	}
}

func TestWireSessionEventsLeaveOutEmptyOptionals(t *testing.T) {
	wire := Wire{SessionID: "s"}
	require.NotContains(t, wire.SessionStart("startup", ""), "model")
	require.NotContains(t, wire.StopFailure("boom", "", ""), "error_details")
	require.NotContains(t, wire.StopFailure("boom", "", ""), "last_assistant_message")
}
