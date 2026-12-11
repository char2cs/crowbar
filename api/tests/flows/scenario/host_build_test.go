package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestHostBuildValidate(t *testing.T) {
	tests := []struct {
		name    string
		build   scenario.HostBuild
		wantErr error
	}{
		{name: "develop dev", build: scenario.BuildDevelopDev},
		{name: "develop release", build: scenario.BuildDevelopRelease},
		{name: "unknown", build: "develop-nightly", wantErr: scenario.ErrUnknownBuild},
		{name: "empty", wantErr: scenario.ErrUnknownBuild},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.build.Validate(), tc.wantErr)
		})
	}
}
