package play_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestStepsForDropsShellDrivingStepsOnHeadlessSurfaces(t *testing.T) {
	advance := time.Second
	steps := []script.Step{
		{Key: "mod+n"},
		{Post: &invoke.Call{Action: "a"}},
		{Type: "hello"},
		{Click: &gesture.Click{}},
		{RightClick: "row"},
		{Drag: &gesture.StepDrag{}},
		{Menu: &gesture.StepMenu{}},
		{ClockAdvance: &advance},
		{PaneEval: &inspect.PaneEval{}},
		{PaneQuery: &inspect.PaneQuery{}},
		{PaneCheck: &inspect.PaneCheck{}},
		{ShellWait: &gesture.ShellWait{}},
		{WaitFor: &invoke.WaitFor{Event: "e"}},
	}
	tests := []struct {
		name    string
		surface kind.Surface
		want    int
	}{
		{name: "api keeps only what the link can do", surface: kind.SurfaceAPI, want: 2},
		{name: "cli keeps only what the link can do", surface: kind.SurfaceCLI, want: 2},
		{name: "shell keeps every step", surface: kind.SurfaceShell, want: len(steps)},
		{name: "pane keeps every step", surface: kind.SurfacePane, want: len(steps)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Len(t, play.StepsFor(steps, tc.surface), tc.want)
		})
	}
}

func TestChecksForDropsShellChecksOnHeadlessSurfaces(t *testing.T) {
	checks := []script.Check{
		{Get: &invoke.Call{Action: "a"}},
		{Shell: &gesture.ShellCheck{}},
		{Pane: &inspect.PaneQuery{}},
		{PaneAt: &inspect.PaneCheck{}},
		{Stream: "ready"},
	}
	tests := []struct {
		name    string
		surface kind.Surface
		want    int
	}{
		{name: "api", surface: kind.SurfaceAPI, want: 2},
		{name: "cli", surface: kind.SurfaceCLI, want: 2},
		{name: "shell", surface: kind.SurfaceShell, want: len(checks)},
		{name: "pane", surface: kind.SurfacePane, want: len(checks)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Len(t, play.ChecksFor(checks, tc.surface), tc.want)
		})
	}
}

func TestStepsForDropsEachShellStepKindOnHeadlessSurfaces(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
	}{
		{name: "right click", step: script.Step{RightClick: "row"}},
		{name: "drag", step: script.Step{Drag: &gesture.StepDrag{}}},
		{name: "menu", step: script.Step{Menu: &gesture.StepMenu{}}},
		{name: "wait declared for the shell", step: script.Step{Surface: kind.SurfaceShell, WaitFor: &invoke.WaitFor{Event: "e"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			steps := []script.Step{tc.step}
			require.Empty(t, play.StepsFor(steps, kind.SurfaceAPI))
			require.Len(t, play.StepsFor(steps, kind.SurfaceShell), 1)
		})
	}
}
