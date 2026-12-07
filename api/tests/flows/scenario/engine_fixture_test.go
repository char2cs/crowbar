package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestEngineFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture scenario.EngineFixture
		wantErr error
	}{
		{name: "all listeners", fixture: scenario.EngineFixture{Listen: []scenario.Listener{"unix", "tcp", "tls"}}},
		{name: "none", wantErr: scenario.ErrNoListener},
		{name: "unknown", fixture: scenario.EngineFixture{Listen: []scenario.Listener{"quic"}}, wantErr: scenario.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
