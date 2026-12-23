package script_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestCheckValidate(t *testing.T) {
	all := []kind.Surface{kind.SurfaceAPI, kind.SurfaceCLI, kind.SurfaceShell, kind.SurfacePane}
	apiOnly := []kind.Surface{kind.SurfaceAPI}
	tests := []struct {
		name     string
		check    script.Check
		declared []kind.Surface
		wantErr  error
	}{
		{name: "get", check: script.Check{Get: &invoke.Call{Action: "thread.get"}}, declared: all},
		{name: "stream", check: script.Check{Stream: "turn.finished"}, declared: apiOnly},
		{name: "wait-for", check: script.Check{WaitFor: &invoke.WaitFor{Event: "entity", Deadline: time.Second}}, declared: apiOnly},
		{name: "wait-for without a deadline", check: script.Check{WaitFor: &invoke.WaitFor{Event: "entity"}}, declared: apiOnly, wantErr: invoke.ErrNoDeadline},
		{name: "file", check: script.Check{File: &invoke.FileCheck{Path: "README.md"}}, declared: apiOnly},
		{name: "cli", check: script.Check{CLI: &invoke.CLICall{Args: []string{"pair"}}}, declared: all},
		{name: "pane", check: script.Check{Pane: &inspect.PaneQuery{Label: "Chat"}}, declared: all},
		{name: "shell", check: script.Check{Shell: &gesture.ShellCheck{ID: "tab-1"}}, declared: all},
		{name: "shell without shell", check: script.Check{Shell: &gesture.ShellCheck{ID: "tab-1"}}, declared: apiOnly, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "shell without id", check: script.Check{Shell: &gesture.ShellCheck{}}, declared: all, wantErr: kind.ErrMissingField},
		{name: "empty", check: script.Check{}, declared: all, wantErr: kind.ErrMemberCount},
		{name: "pane check", check: script.Check{PaneAt: &inspect.PaneCheck{Label: "Chat", Script: "1", Expect: map[string]any{"/a": 1}}}, declared: all},
		{name: "pane without pane", check: script.Check{Pane: &inspect.PaneQuery{Label: "Chat"}}, declared: apiOnly, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "a host on a call", check: script.Check{Host: "old", Get: &invoke.Call{Action: "hello.get"}}, declared: all},
		{name: "a host on a check that calls nothing", check: script.Check{Host: "old", File: &invoke.FileCheck{Path: "README.md"}}, declared: all, wantErr: script.ErrHostWithoutCall},
		{name: "file without path", check: script.Check{File: &invoke.FileCheck{}}, declared: all, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(tc.declared), tc.wantErr)
		})
	}
}
