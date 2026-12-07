package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func outcomeOf(
	c variant.Case,
	repetition int,
	status variant.Status,
	err error,
) variant.Outcome {
	return variant.Outcome{Job: variant.Job{Case: c, Repetition: repetition}, Status: status, Err: err}
}

func statusesOf(
	outcomes []variant.Outcome,
) (
	statuses []variant.Status,
) {
	for _, outcome := range outcomes {
		statuses = append(statuses, outcome.Status)
	}
	return statuses
}

func TestFold(t *testing.T) {
	steady := variant.Case{ID: "UF-A-01", Variant: "steady"}
	other := variant.Case{ID: "UF-B-01", Variant: "steady"}
	pass, fail, skip := variant.StatusPassed, variant.StatusFailed, variant.StatusSkipped
	tests := []struct {
		name string
		in   []variant.Outcome
		want []variant.Status
	}{
		{name: "all passes stay a pass", in: []variant.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, pass, nil)}, want: []variant.Status{pass}},
		{name: "one failure fails the case", in: []variant.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, fail, errBoom), outcomeOf(steady, 3, pass, nil)}, want: []variant.Status{fail}},
		{name: "skip without failure skips", in: []variant.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, skip, variant.ErrSkipped)}, want: []variant.Status{skip}},
		{name: "failure beats skip", in: []variant.Outcome{outcomeOf(steady, 1, skip, variant.ErrSkipped), outcomeOf(steady, 2, fail, errBoom)}, want: []variant.Status{fail}},
		{name: "cases keep first-seen order", in: []variant.Outcome{outcomeOf(other, 1, pass, nil), outcomeOf(steady, 1, fail, errBoom), outcomeOf(other, 2, pass, nil)}, want: []variant.Status{pass, fail}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, statusesOf(variant.Fold(tc.in)))
		})
	}
}

func TestFoldKeepsTheFailureCause(t *testing.T) {
	steady := variant.Case{ID: "UF-A-01", Variant: "steady"}
	folded := variant.Fold([]variant.Outcome{
		outcomeOf(steady, 1, variant.StatusPassed, nil),
		outcomeOf(steady, 2, variant.StatusFailed, errBoom),
	})
	require.Len(t, folded, 1)
	require.ErrorIs(t, folded[0].Err, errBoom)
}
