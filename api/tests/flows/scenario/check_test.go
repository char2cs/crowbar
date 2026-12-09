package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestCheckValidate(t *testing.T) {
	all := []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceCLI, scenario.SurfaceShell, scenario.SurfacePane}
	apiOnly := []scenario.Surface{scenario.SurfaceAPI}
	tests := []struct {
		name     string
		check    scenario.Check
		declared []scenario.Surface
		wantErr  error
	}{
		{name: "get", check: scenario.Check{Get: &scenario.Call{Action: "thread.get"}}, declared: all},
		{name: "stream", check: scenario.Check{Stream: "turn.finished"}, declared: apiOnly},
		{name: "file", check: scenario.Check{File: &scenario.FileCheck{Path: "README.md"}}, declared: apiOnly},
		{name: "cli", check: scenario.Check{CLI: &scenario.CLICall{Args: []string{"pair"}}}, declared: all},
		{name: "pane", check: scenario.Check{Pane: &scenario.PaneQuery{Label: "Chat"}}, declared: all},
		{name: "shell", check: scenario.Check{Shell: &scenario.ShellCheck{ID: "tab-1"}}, declared: all},
		{name: "shell without shell", check: scenario.Check{Shell: &scenario.ShellCheck{ID: "tab-1"}}, declared: apiOnly, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "shell without id", check: scenario.Check{Shell: &scenario.ShellCheck{}}, declared: all, wantErr: scenario.ErrMissingField},
		{name: "empty", check: scenario.Check{}, declared: all, wantErr: scenario.ErrMemberCount},
		{name: "pane check", check: scenario.Check{PaneAt: &scenario.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"/a": 1}}}, declared: all},
		{name: "pane without pane", check: scenario.Check{Pane: &scenario.PaneQuery{Label: "Chat"}}, declared: apiOnly, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "file without path", check: scenario.Check{File: &scenario.FileCheck{}}, declared: all, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(tc.declared), tc.wantErr)
		})
	}
}
