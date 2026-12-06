package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestTelemetryValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  script.Action
		wantErr error
	}{
		{name: "tokens", action: script.Telemetry{InputTokens: 4}},
		{name: "negative", action: script.Telemetry{InputTokens: -4}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
