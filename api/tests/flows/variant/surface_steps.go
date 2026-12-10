package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func drivesShell(
	step scenario.Step,
) bool {
	return usesInput(step) || timesOrPanes(step)
}

func usesInput(
	step scenario.Step,
) bool {
	return typesOrPresses(step) || pointsOrPastes(step) || dragsOrMenus(step)
}

func timesOrPanes(
	step scenario.Step,
) bool {
	return step.ClockAdvance != nil || step.ShellWait != nil || drivesPane(step)
}

func typesOrPresses(
	step scenario.Step,
) bool {
	return step.Key != "" || step.Type != ""
}

func pointsOrPastes(
	step scenario.Step,
) bool {
	return step.Click != nil || step.RightClick != "" || step.Paste != nil
}

func dragsOrMenus(
	step scenario.Step,
) bool {
	return step.Drag != nil || step.Menu != nil
}

func drivesPane(
	step scenario.Step,
) bool {
	return step.PaneEval != nil || readsPane(step)
}

func readsPane(
	step scenario.Step,
) bool {
	return step.PaneCheck != nil || step.PaneQuery != nil
}

func observesShell(
	check scenario.Check,
) bool {
	return check.Shell != nil || observesPane(check)
}

func observesPane(
	check scenario.Check,
) bool {
	return check.Pane != nil || check.PaneAt != nil
}

func headless(
	surface scenario.Surface,
) bool {
	return surface == scenario.SurfaceAPI || surface == scenario.SurfaceCLI
}

func stepsFor(
	steps []scenario.Step,
	surface scenario.Surface,
) (
	kept []scenario.Step,
) {
	if !headless(surface) {
		return steps
	}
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
) (
	kept []scenario.Check,
) {
	if !headless(surface) {
		return checks
	}
	for _, check := range checks {
		if !observesShell(check) {
			kept = append(kept, check)
		}
	}
	return kept
}
