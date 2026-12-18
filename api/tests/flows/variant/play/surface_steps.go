package play

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func drivesShell(
	step script.Step,
) bool {
	return usesInput(step) || timesOrPanes(step)
}

func usesInput(
	step script.Step,
) bool {
	return typesOrPresses(step) || pointsOrPastes(step) || dragsOrMenus(step)
}

func timesOrPanes(
	step script.Step,
) bool {
	return step.ClockAdvance != nil || step.ShellWait != nil || drivesPane(step)
}

func typesOrPresses(
	step script.Step,
) bool {
	return step.Key != "" || step.Type != ""
}

func pointsOrPastes(
	step script.Step,
) bool {
	return step.Click != nil || step.RightClick != "" || step.Paste != nil
}

func dragsOrMenus(
	step script.Step,
) bool {
	return step.Drag != nil || step.Menu != nil
}

func drivesPane(
	step script.Step,
) bool {
	return step.PaneEval != nil || readsPane(step)
}

func readsPane(
	step script.Step,
) bool {
	return step.PaneCheck != nil || step.PaneQuery != nil
}

func observesShell(
	check script.Check,
) bool {
	return check.Shell != nil || observesPane(check)
}

func observesPane(
	check script.Check,
) bool {
	return check.Pane != nil || check.PaneAt != nil
}

func headless(
	surface kind.Surface,
) bool {
	return surface == kind.SurfaceAPI || surface == kind.SurfaceCLI
}

func StepsFor(
	steps []script.Step,
	surface kind.Surface,
) (
	kept []script.Step,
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

func ChecksFor(
	checks []script.Check,
	surface kind.Surface,
) (
	kept []script.Check,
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
