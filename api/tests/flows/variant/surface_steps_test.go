package variant_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestStepsForDropsShellDrivingStepsOnHeadlessSurfaces(t *testing.T) {
	advance := time.Second
	steps := []scenario.Step{
		{Key: "mod+n"},
		{Post: &scenario.Call{Action: "a"}},
		{Type: "hello"},
		{Click: &scenario.Click{}},
		{RightClick: "row"},
		{Drag: &scenario.StepDrag{}},
		{Menu: &scenario.StepMenu{}},
		{ClockAdvance: &advance},
		{PaneEval: &scenario.PaneEval{}},
		{PaneQuery: &scenario.PaneQuery{}},
		{PaneCheck: &scenario.PaneCheck{}},
		{ShellWait: &scenario.ShellWait{}},
		{WaitFor: &scenario.WaitFor{Event: "e"}},
	}
	tests := []struct {
		name    string
		surface scenario.Surface
		want    int
	}{
		{name: "api keeps only what the link can do", surface: scenario.SurfaceAPI, want: 2},
		{name: "cli keeps only what the link can do", surface: scenario.SurfaceCLI, want: 2},
		{name: "shell keeps every step", surface: scenario.SurfaceShell, want: len(steps)},
		{name: "pane keeps every step", surface: scenario.SurfacePane, want: len(steps)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Len(t, variant.StepsFor(steps, tc.surface), tc.want)
		})
	}
}

func TestChecksForDropsShellChecksOnHeadlessSurfaces(t *testing.T) {
	checks := []scenario.Check{
		{Get: &scenario.Call{Action: "a"}},
		{Shell: &scenario.ShellCheck{}},
		{Pane: &scenario.PaneQuery{}},
		{PaneAt: &scenario.PaneCheck{}},
		{Stream: "ready"},
	}
	tests := []struct {
		name    string
		surface scenario.Surface
		want    int
	}{
		{name: "api", surface: scenario.SurfaceAPI, want: 2},
		{name: "cli", surface: scenario.SurfaceCLI, want: 2},
		{name: "shell", surface: scenario.SurfaceShell, want: len(checks)},
		{name: "pane", surface: scenario.SurfacePane, want: len(checks)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Len(t, variant.ChecksFor(checks, tc.surface), tc.want)
		})
	}
}

func TestStepsForDropsEachShellStepKindOnHeadlessSurfaces(t *testing.T) {
	tests := []struct {
		name string
		step scenario.Step
	}{
		{name: "right click", step: scenario.Step{RightClick: "row"}},
		{name: "drag", step: scenario.Step{Drag: &scenario.StepDrag{}}},
		{name: "menu", step: scenario.Step{Menu: &scenario.StepMenu{}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			steps := []scenario.Step{tc.step}
			require.Empty(t, variant.StepsFor(steps, scenario.SurfaceAPI))
			require.Len(t, variant.StepsFor(steps, scenario.SurfaceShell), 1)
		})
	}
}
