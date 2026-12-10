package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestProviderViewOf(t *testing.T) {
	full := domain.AgentProvider{
		ID: "claude", DisplayName: "Claude", Icon: "c", Connected: true, Enabled: true, MCPEnabled: true,
		SignIn: "oauth", Compaction: true, ShellStop: true, Hotswap: true, HasTerminal: true,
		PromptAcceptsDuring: []string{"turn"}, TerminalStartHere: true, ModelSelect: true, EffortSelect: true,
		ActivityEvents: []string{"tool"}, Models: []string{"m1"}, Efforts: map[string][]string{"m1": {"low"}},
		DefaultModel: "m1", DefaultEfforts: map[string]string{"m1": "low"}, PermissionLevels: []string{"ask"},
	}
	tests := []struct {
		name   string
		source domain.AgentProvider
		want   model.ProviderView
	}{
		{"empty", domain.AgentProvider{}, model.ProviderView{}},
		{
			"every field",
			full,
			model.ProviderView{
				ID: "claude", DisplayName: "Claude", Icon: "c", Connected: true, Enabled: true, MCPEnabled: true,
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
			assert.Equal(t, tc.want, model.ProviderViewOf(tc.source))
		})
	}
}
