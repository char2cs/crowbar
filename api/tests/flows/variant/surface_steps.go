package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func drivesShell(
	step scenario.Step,
) bool {
	return step.Key != "" || step.Type != "" || step.Click != nil || step.ClockAdvance != nil || step.PaneEval != nil || step.PaneQuery != nil
}

func headless(
	surface scenario.Surface,
) bool {
	return surface == scenario.SurfaceAPI || surface == scenario.SurfaceCLI
}

func stepsFor(
	steps []scenario.Step,
	surface scenario.Surface,
) []scenario.Step {
	if !headless(surface) {
		return steps
	}
	kept := make([]scenario.Step, 0, len(steps))
	for _, step := range steps {
		if !drivesShell(step) {
			kept = append(kept, step)
		}
	}
	return kept
}

func checksFor(
	checks []scenario.Check,
	surface scenario.Surface,
) []scenario.Check {
	if !headless(surface) {
		return checks
	}
	kept := make([]scenario.Check, 0, len(checks))
	for _, check := range checks {
		if check.Shell == nil && check.Pane == nil {
			kept = append(kept, check)
		}
	}
	return kept
}
