package verdict_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func outcomeOf(
	c verdict.Case,
	repetition int,
	status verdict.Status,
	err error,
) verdict.Outcome {
	return verdict.Outcome{Job: verdict.Job{Case: c, Repetition: repetition}, Status: status, Err: err}
}

func statusesOf(
	outcomes []verdict.Outcome,
) (
	statuses []verdict.Status,
) {
	for _, outcome := range outcomes {
		statuses = append(statuses, outcome.Status)
	}
	return statuses
}

func TestFold(t *testing.T) {
	steady := verdict.Case{ID: "UF-A-01", Variant: "steady"}
	other := verdict.Case{ID: "UF-B-01", Variant: "steady"}
	pass, fail, skip := verdict.StatusPassed, verdict.StatusFailed, verdict.StatusSkipped
	tests := []struct {
		name string
		in   []verdict.Outcome
		want []verdict.Status
	}{
		{name: "all passes stay a pass", in: []verdict.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, pass, nil)}, want: []verdict.Status{pass}},
		{name: "one failure fails the case", in: []verdict.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, fail, double.ErrBoom), outcomeOf(steady, 3, pass, nil)}, want: []verdict.Status{fail}},
		{name: "skip without failure skips", in: []verdict.Outcome{outcomeOf(steady, 1, pass, nil), outcomeOf(steady, 2, skip, verdict.ErrSkipped)}, want: []verdict.Status{skip}},
		{name: "failure beats skip", in: []verdict.Outcome{outcomeOf(steady, 1, skip, verdict.ErrSkipped), outcomeOf(steady, 2, fail, double.ErrBoom)}, want: []verdict.Status{fail}},
		{name: "cases keep first-seen order", in: []verdict.Outcome{outcomeOf(other, 1, pass, nil), outcomeOf(steady, 1, fail, double.ErrBoom), outcomeOf(other, 2, pass, nil)}, want: []verdict.Status{pass, fail}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, statusesOf(verdict.Fold(tc.in)))
		})
	}
}

func TestFoldKeepsTheFailureCause(t *testing.T) {
	steady := verdict.Case{ID: "UF-A-01", Variant: "steady"}
	folded := verdict.Fold([]verdict.Outcome{
		outcomeOf(steady, 1, verdict.StatusPassed, nil),
		outcomeOf(steady, 2, verdict.StatusFailed, double.ErrBoom),
	})
	require.Len(t, folded, 1)
	require.ErrorIs(t, folded[0].Err, double.ErrBoom)
}
