package catalog

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func checkSteps(
	sorted []step.Step,
) error {
	names := make(map[string]bool, len(sorted))
	for i, s := range sorted {
		if fault := stepFault(s); fault != "" {
			return stepError(s, fault)
		}
		if i > 0 && sorted[i-1].Number == s.Number {
			return stepError(s, "duplicate step number")
		}
		if names[s.Name] {
			return stepError(s, "duplicate step name")
		}
		names[s.Name] = true
	}
	return nil
}

func stepFault(
	s step.Step,
) string {
	switch {
	case s.Number < 1:
		return "step number must be >= 1"
	case !validStepName(s.Name):
		return "invalid step name"
	case s.Phase != step.PreOpen && s.Phase != step.PostOpen:
		return fmt.Sprintf("invalid phase %d", uint8(s.Phase))
	case s.From < 0 || (s.To != s.From && !s.Bumps()):
		return fmt.Sprintf("invalid layout range %d->%d", s.From, s.To)
	case s.Phase == step.PostOpen && s.Bumps():
		return "only pre-open steps may bump the layout"
	case s.Recurs && s.Bumps():
		return "a layout bump cannot recur"
	case s.Plan == nil:
		return "missing plan"
	default:
		return ""
	}
}

func bumpChain(
	sorted []step.Step,
) (
	known int,
	err error,
) {
	from := make(map[int]bool)
	for _, s := range sorted {
		if !s.Bumps() {
			continue
		}
		if from[s.From] {
			return 0, stepError(s, fmt.Sprintf("more than one bump from layout %d", s.From))
		}
		from[s.From] = true
	}
	for from[known] {
		known++
	}
	if known != len(from) {
		return 0, fmt.Errorf("migrate: catalog: gap in layout chain: no bump from layout %d", known)
	}
	return known, nil
}

func checkPlacement(
	sorted []step.Step,
	known int,
) error {
	bumpNumber := make(map[int]int, known)
	for _, s := range sorted {
		if s.Bumps() {
			bumpNumber[s.From] = s.Number
		}
	}
	for _, s := range sorted {
		if s.Bumps() {
			continue
		}
		if fault := placementFault(s, known, bumpNumber); fault != "" {
			return stepError(s, fault)
		}
	}
	return nil
}

func placementFault(
	s step.Step,
	known int,
	bumpNumber map[int]int,
) string {
	switch {
	case s.Phase == step.PostOpen && s.From != known:
		return fmt.Sprintf("post-open step must sit at the known layout %d, not %d", known, s.From)
	case s.Phase == step.PostOpen:
		return ""
	case s.From > known:
		return fmt.Sprintf("in-layout step at layout %d is beyond the known layout %d", s.From, known)
	case s.From < known && s.Number > bumpNumber[s.From]:
		return fmt.Sprintf("in-layout step at layout %d must precede the bump (step %d)", s.From, bumpNumber[s.From])
	default:
		return ""
	}
}

func stepError(
	s step.Step,
	fault string,
) error {
	return fmt.Errorf("migrate: catalog: step %d %q: %s", s.Number, s.Name, fault)
}
