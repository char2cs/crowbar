package wire

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
)

func TestWireAgentEvents(t *testing.T) {
	wire := Wire{SessionID: "s", TranscriptPath: "/t", Cwd: "/ws", PromptID: "p", PermissionMode: "default", Effort: "low"}
	scope := payload.Scope{AgentID: "a1", AgentType: "general"}
	tests := []wireCase{
		{name: "start", got: wire.SubagentStart(scope), event: "SubagentStart", keys: payload.Payload{"agent_id": "a1", "agent_type": "general"}},
		{
			name: "stop", got: wire.SubagentStop(scope, "report", nil), event: "SubagentStop",
			keys: payload.Payload{"last_assistant_message": "report", "agent_transcript_path": "/t", "background_tasks": []any{}},
		},
		{name: "stop without report", got: wire.SubagentStop(scope, "", nil), event: "SubagentStop", absent: []string{"last_assistant_message"}},
		{
			name: "task created", got: wire.Task("TaskCreated", payload.Scope{}, "1", "Plan", "detail"), event: "TaskCreated",
			keys: payload.Payload{"task_id": "1", "task_subject": "Plan", "task_description": "detail"},
		},
		{
			name: "task bare", got: wire.Task("TaskCompleted", scope, "1", "", ""), event: "TaskCompleted",
			keys: payload.Payload{"task_id": "1", "agent_id": "a1"}, absent: []string{"task_subject", "task_description"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertWire(t, tc)
		})
	}
}
