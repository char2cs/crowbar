package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestMemberRules(t *testing.T) {
	all := []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceCLI, scenario.SurfaceShell, scenario.SurfacePane}
	tests := []struct {
		name     string
		step     scenario.Step
		declared []scenario.Surface
		wantErr  error
	}{
		{name: "one member", step: scenario.Step{Key: "enter"}, declared: all},
		{name: "no member", step: scenario.Step{}, declared: all, wantErr: scenario.ErrMemberCount},
		{name: "two members", step: scenario.Step{Key: "a", Type: "b"}, declared: all, wantErr: scenario.ErrMemberCount},
		{name: "surface missing", step: scenario.Step{Key: "enter"}, declared: []scenario.Surface{scenario.SurfaceAPI}, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "member invalid", step: scenario.Step{Post: &scenario.Call{}}, declared: all, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
