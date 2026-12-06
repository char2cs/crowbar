package main

import (
	"testing"
)

func TestWireToolEvents(t *testing.T) {
	wire := Wire{SessionID: "s", TranscriptPath: "/t", Cwd: "/ws", PromptID: "p", PermissionMode: "default", Effort: "low"}
	call := ToolCall{ID: "t1", Name: "Bash", Input: Payload{"command": "ls"}}
	tests := []wireCase{
		{name: "pre", got: wire.PreTool(call), event: "PreToolUse", keys: Payload{"tool_name": "Bash", "tool_use_id": "t1"}},
		{
			name: "post", got: wire.PostTool(call, "ok", 40), event: "PostToolUse",
			keys: Payload{"tool_response": "ok", "duration_ms": 40},
		},
		{
			name: "failure", got: wire.ToolFailure(call, "boom", 5), event: "PostToolUseFailure",
			keys: Payload{"error": "boom", "is_interrupt": false, "duration_ms": 5},
		},
		{
			name: "interruption", got: wire.ToolInterruption(call, "boom", 5), event: "PostToolUseFailure",
			keys: Payload{"error": "boom", "is_interrupt": true, "duration_ms": 5},
		},
		{
			name: "permission with suggestions", got: wire.Permission(call, []map[string]any{{"type": "addRules"}}),
			event: "PermissionRequest", keys: Payload{"permission_suggestions": []map[string]any{{"type": "addRules"}}},
		},
		{name: "permission bare", got: wire.Permission(call, nil), event: "PermissionRequest", absent: []string{"permission_suggestions"}},
		{
			name: "elicitation", got: wire.Elicitation("Pick", "srv", "form", map[string]any{"type": "object"}), event: "Elicitation",
			keys: Payload{"message": "Pick", "mcp_server_name": "srv", "mode": "form", "requested_schema": map[string]any{"type": "object"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertWire(t, tc)
		})
	}
}
