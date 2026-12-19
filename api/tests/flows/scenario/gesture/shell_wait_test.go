package gesture_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func TestShellWaitValidate(t *testing.T) {
	tests := []struct {
		name    string
		wait    gesture.ShellWait
		wantErr error
	}{
		{name: "an element with a deadline", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "tab-1", Deadline: time.Second}}},
		{name: "no deadline", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "tab-1"}}, wantErr: gesture.ErrNoShellDeadline},
		{name: "no id", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{Deadline: time.Second}}, wantErr: kind.ErrMissingField},
		{name: "unknown state", wait: gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "x", State: "glowing", Deadline: time.Second}}, wantErr: gesture.ErrUnknownState},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.wait.Validate(), tc.wantErr)
		})
	}
}

func TestStepShellWaitIsAShellMember(t *testing.T) {
	wait := &gesture.ShellWait{ShellCheck: gesture.ShellCheck{ID: "screen", Text: "ready", Deadline: time.Second}}
	tests := []struct {
		name     string
		step     script.Step
		declared []kind.Surface
		wantErr  error
	}{
		{name: "declared shell", step: script.Step{ShellWait: wait}, declared: []kind.Surface{kind.SurfaceShell}},
		{name: "shell not declared", step: script.Step{ShellWait: wait}, declared: []kind.Surface{kind.SurfaceAPI}, wantErr: kind.ErrSurfaceNotDeclared},
		{name: "pinned to another surface", step: script.Step{Surface: kind.SurfaceAPI, ShellWait: wait}, declared: []kind.Surface{kind.SurfaceAPI, kind.SurfaceShell}, wantErr: script.ErrSurfaceMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.step.Validate(tc.declared), tc.wantErr)
		})
	}
}
