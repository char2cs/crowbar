package provider_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

func TestToolSwitchMCPEnabled(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		stored  []domain.AgentProviderPreference
		failing error
		want    bool
		wantErr error
	}{
		{name: "unset means on", want: true},
		{name: "switched off", stored: []domain.AgentProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}},
		{name: "stored on", stored: []domain.AgentProviderPreference{{ProviderID: "alpha"}}, want: true},
		{name: "other provider's switch is ignored", stored: []domain.AgentProviderPreference{{ProviderID: "beta", MCPDisabled: true}}, want: true},
		{name: "store failure", failing: boom, wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := newPreferences(tt.stored...)
			prefs.failing = tt.failing

			got, err := provider.NewToolSwitch(prefs).MCPEnabled(t.Context(), "alpha")

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
