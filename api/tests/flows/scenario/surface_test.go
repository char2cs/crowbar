package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestSurfaceValidate(t *testing.T) {
	tests := []struct {
		name    string
		surface scenario.Surface
		wantErr error
	}{
		{name: "api", surface: scenario.SurfaceAPI},
		{name: "cli", surface: scenario.SurfaceCLI},
		{name: "shell", surface: scenario.SurfaceShell},
		{name: "pane", surface: scenario.SurfacePane},
		{name: "unknown", surface: "mobile", wantErr: scenario.ErrUnknownSurface},
		{name: "empty", surface: "", wantErr: scenario.ErrUnknownSurface},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.surface.Validate(), tc.wantErr)
		})
	}
}
