package toolswitch_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"

	"github.com/stretchr/testify/require"
)

func TestToolSwitchMCPEnabled(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		stored  []agent.ProviderPreference
		failing error
		want    bool
		wantErr error
	}{
		{name: "unset means on", want: true},
		{name: "switched off", stored: []agent.ProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}},
		{name: "stored on", stored: []agent.ProviderPreference{{ProviderID: "alpha"}}, want: true},
		{name: "other provider's switch is ignored", stored: []agent.ProviderPreference{{ProviderID: "beta", MCPDisabled: true}}, want: true},
		{name: "store failure", failing: boom, wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := memory.NewProviderPreferences(tt.stored...)
			prefs.Failing = tt.failing

			got, err := toolswitch.NewSwitch(prefs).MCPEnabled(t.Context(), "alpha")

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
