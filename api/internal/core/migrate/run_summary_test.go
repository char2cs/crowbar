package migrate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunSummary_Describe(t *testing.T) {
	var none *RunSummary
	cases := []struct {
		name string
		sum  *RunSummary
		want string
	}{
		{name: "nil", sum: none, want: "none"},
		{name: "not finished", sum: &RunSummary{ID: "r1", LayoutFrom: 1}, want: "r1   not finished   layout 1"},
		{
			name: "failed with version and error",
			sum:  &RunSummary{ID: "r2", Outcome: "failed", Error: "boom", Version: "v", LayoutFrom: 1, LayoutTo: 2},
			want: "r2   failed   layout 1 -> 2   version v   error: boom",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.sum.describe())
		})
	}
}

func TestRunSummary_Fold(t *testing.T) {
	sum := RunSummary{Counts: Counts{}}

	sum.fold(record{Kind: "step.done", Counts: Counts{"n": 2}})
	sum.fold(record{Kind: "step.done", Counts: Counts{"n": 3}})
	sum.fold(record{Kind: "checkpoint", Counts: Counts{"n": 100}})
	sum.fold(record{Kind: "run.end", Outcome: "failed", Error: "boom", To: intPtr(4)})

	assert.Equal(t, Counts{"n": 5}, sum.Counts)
	assert.Equal(t, "failed", sum.Outcome)
	assert.Equal(t, "boom", sum.Error)
	assert.Equal(t, 4, sum.LayoutTo)
}
