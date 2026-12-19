package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

func TestEngineFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture arrange.EngineFixture
		wantErr error
	}{
		{name: "all listeners", fixture: arrange.EngineFixture{Listen: []condition.Listener{"unix", "tcp", "tls"}}},
		{name: "none", wantErr: arrange.ErrNoListener},
		{name: "unknown", fixture: arrange.EngineFixture{Listen: []condition.Listener{"quic"}}, wantErr: condition.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
