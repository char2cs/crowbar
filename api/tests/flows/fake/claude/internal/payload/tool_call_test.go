package payload

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToolCallFields(t *testing.T) {
	tests := []struct {
		name string
		call ToolCall
		want Payload
	}{
		{
			name: "plain",
			call: ToolCall{ID: "t1", Name: "Read", Input: Payload{"file_path": "a"}},
			want: Payload{"tool_name": "Read", "tool_input": Payload{"file_path": "a"}, "tool_use_id": "t1"},
		},
		{
			name: "no input",
			call: ToolCall{ID: "t2", Name: "Bash"},
			want: Payload{"tool_name": "Bash", "tool_input": Payload{}, "tool_use_id": "t2"},
		},
		{
			name: "mcp inside a subagent",
			call: ToolCall{ID: "t3", Name: "mcp__crw_git__branch_out", MCPServer: "crw_git", Scope: Scope{AgentID: "s", AgentType: "general"}},
			want: Payload{
				"tool_name": "mcp__crw_git__branch_out", "tool_input": Payload{}, "tool_use_id": "t3",
				"mcp_server": Payload{"name": "crw_git", "source": "dynamic"},
				"agent_id":   "s", "agent_type": "general",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.call.Fields())
		})
	}
}
