package kind_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestSurfaceValidate(t *testing.T) {
	tests := []struct {
		name    string
		surface kind.Surface
		wantErr error
	}{
		{name: "api", surface: kind.SurfaceAPI},
		{name: "cli", surface: kind.SurfaceCLI},
		{name: "shell", surface: kind.SurfaceShell},
		{name: "pane", surface: kind.SurfacePane},
		{name: "unknown", surface: "mobile", wantErr: kind.ErrUnknownSurface},
		{name: "empty", surface: "", wantErr: kind.ErrUnknownSurface},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.surface.Validate(), tc.wantErr)
		})
	}
}
