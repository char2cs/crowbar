package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestShellWaitValidate(t *testing.T) {
	tests := []struct {
		name    string
		wait    scenario.ShellWait
		wantErr error
	}{
		{name: "an element with a deadline", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "tab-1", Deadline: time.Second}}},
		{name: "no deadline", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "tab-1"}}, wantErr: scenario.ErrNoShellDeadline},
		{name: "no id", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{Deadline: time.Second}}, wantErr: scenario.ErrMissingField},
		{name: "unknown state", wait: scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "x", State: "glowing", Deadline: time.Second}}, wantErr: scenario.ErrUnknownState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.wait.Validate(), tc.wantErr)
		})
	}
}

func TestStepShellWaitIsAShellMember(t *testing.T) {
	wait := &scenario.ShellWait{ShellCheck: scenario.ShellCheck{ID: "screen", Text: "ready", Deadline: time.Second}}
	tests := []struct {
		name     string
		step     scenario.Step
		declared []scenario.Surface
		wantErr  error
	}{
		{name: "declared shell", step: scenario.Step{ShellWait: wait}, declared: []scenario.Surface{scenario.SurfaceShell}},
		{name: "shell not declared", step: scenario.Step{ShellWait: wait}, declared: []scenario.Surface{scenario.SurfaceAPI}, wantErr: scenario.ErrSurfaceNotDeclared},
		{name: "pinned to another surface", step: scenario.Step{Surface: scenario.SurfaceAPI, ShellWait: wait}, declared: []scenario.Surface{scenario.SurfaceAPI, scenario.SurfaceShell}, wantErr: scenario.ErrSurfaceMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
