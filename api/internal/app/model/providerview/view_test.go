package providerview_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
)

func TestProviderViewOf(t *testing.T) {
	full := agent.Provider{
		ID: "claude", DisplayName: "Claude", Icon: "c", Custom: true, Connected: true, Enabled: true, MCPEnabled: true, MCPSupported: true,
		SignIn: "oauth", Compaction: true, ShellStop: true, Hotswap: true, HasTerminal: true,
		PromptAcceptsDuring: []string{"turn"}, TerminalStartHere: true, ModelSelect: true, EffortSelect: true,
		ActivityEvents: []string{"tool"}, Models: []string{"m1"}, Efforts: map[string][]string{"m1": {"low"}},
		DefaultModel: "m1", DefaultEfforts: map[string]string{"m1": "low"}, PermissionLevels: []string{"ask"},
	}
	tests := []struct {
		name   string
		source agent.Provider
		want   providerview.View
	}{
		{"empty", agent.Provider{}, providerview.View{}},
		{
			"every field",
			full,
			providerview.View{
				ID: "claude", DisplayName: "Claude", Icon: "c", Custom: true, Connected: true, Enabled: true, MCPEnabled: true, MCPSupported: true,
				Compaction: true, ShellStop: true, Hotswap: true, SignIn: "oauth",
				PromptAcceptsDuring: []string{"turn"}, HasTerminal: true, TerminalStartHere: true,
				ModelSelect: true, EffortSelect: true, ActivityEvents: []string{"tool"}, Models: []string{"m1"},
				DefaultModel: "m1", Efforts: map[string][]string{"m1": {"low"}},
				DefaultEfforts: map[string]string{"m1": "low"}, PermissionLevels: []string{"ask"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, providerview.ViewOf(tc.source))
		})
	}
}
