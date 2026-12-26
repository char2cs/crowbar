package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
)

func TestHostBuildValidate(t *testing.T) {
	tests := []struct {
		name    string
		build   arrange.HostBuild
		wantErr error
	}{
		{name: "develop dev", build: arrange.BuildDevelopDev},
		{name: "develop release", build: arrange.BuildDevelopRelease},
		{name: "unknown", build: "develop-nightly", wantErr: arrange.ErrUnknownBuild},
		{name: "empty", wantErr: arrange.ErrUnknownBuild},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.build.Validate(), tc.wantErr)
		})
	}
}
