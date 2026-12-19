package kind_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestMemberRules(t *testing.T) {
	all := []kind.Surface{kind.SurfaceAPI, kind.SurfaceCLI, kind.SurfaceShell, kind.SurfacePane}
	tests := []struct {
		name     string
		step     script.Step
		declared []kind.Surface
		wantErr  error
	}{
		{name: "one member", step: script.Step{Key: "enter"}, declared: all},
		{name: "no member", step: script.Step{}, declared: all, wantErr: kind.ErrMemberCount},
		{name: "two members", step: script.Step{Key: "a", Type: "b"}, declared: all, wantErr: kind.ErrMemberCount},
		{name: "surface missing", step: script.Step{Key: "enter"}, declared: []kind.Surface{kind.SurfaceAPI}, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "member invalid", step: script.Step{Post: &invoke.Call{}}, declared: all, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
