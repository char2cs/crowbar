package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestHostFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture scenario.HostFixture
		wantErr error
	}{
		{name: "named", fixture: scenario.HostFixture{Name: "remote-1", TLS: true}},
		{name: "built from develop", fixture: scenario.HostFixture{Name: "old", Build: scenario.BuildDevelopRelease}},
		{name: "unknown build", fixture: scenario.HostFixture{Name: "old", Build: "develop-nightly"}, wantErr: scenario.ErrUnknownBuild},
		{name: "unnamed", wantErr: scenario.ErrMissingField},
		{name: "a dot in the name", fixture: scenario.HostFixture{Name: "a.b"}, wantErr: scenario.ErrInvalidName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}
