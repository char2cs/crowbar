package payload

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScopeStamp(t *testing.T) {
	tests := []struct {
		name       string
		scope      Scope
		wantInside bool
		want       Payload
	}{
		{name: "main agent", scope: Scope{}, want: Payload{"a": 1}},
		{
			name:       "subagent",
			scope:      Scope{AgentID: "sub", AgentType: "general"},
			wantInside: true,
			want:       Payload{"a": 1, "agent_id": "sub", "agent_type": "general"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantInside, tc.scope.Inside())
			require.Equal(t, tc.want, tc.scope.Stamp(Payload{"a": 1}))
		})
	}
}
