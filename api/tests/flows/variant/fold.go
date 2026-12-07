package variant

import (
	"errors"
	"slices"
)

func Fold(
	outcomes []Outcome,
) (
	folded []Outcome,
) {
	positions := map[Case]int{}
	for _, outcome := range outcomes {
		position, seen := positions[outcome.Job.Case]
		if !seen {
			positions[outcome.Job.Case] = len(folded)
			folded = append(folded, outcome)
			continue
		}
		folded[position] = merge(folded[position], outcome)
	}
	return folded
}

func merge(
	kept Outcome,
	next Outcome,
) Outcome {
	worst := max(kept.Status, next.Status)
	if worst == StatusPassed {
		return kept
	}
	causes := slices.DeleteFunc([]error{kept.Err, next.Err}, func(err error) bool {
		return err == nil
	})
	return Outcome{Job: kept.Job, Status: worst, Err: errors.Join(causes...)}
}
