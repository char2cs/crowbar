package run

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
)

func TestSummary_Describe(t *testing.T) {
	var none *Summary
	cases := []struct {
		name string
		sum  *Summary
		want string
	}{
		{name: "nil", sum: none, want: "none"},
		{name: "not finished", sum: &Summary{ID: "r1", LayoutFrom: 1}, want: "r1   not finished   layout 1"},
		{
			name: "failed with version and error",
			sum:  &Summary{ID: "r2", Outcome: "failed", Error: "boom", Version: "v", LayoutFrom: 1, LayoutTo: 2},
			want: "r2   failed   layout 1 -> 2   version v   error: boom",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.sum.Describe())
		})
	}
}

func TestSummary_Fold(t *testing.T) {
	four := 4
	sum := Summary{Counts: count.Counts{}}

	sum.Fold(ledger.Record{Kind: "step.done", Counts: count.Counts{"n": 2}})
	sum.Fold(ledger.Record{Kind: "step.done", Counts: count.Counts{"n": 3}})
	sum.Fold(ledger.Record{Kind: "checkpoint", Counts: count.Counts{"n": 100}})
	sum.Fold(ledger.Record{Kind: "run.end", Outcome: "failed", Error: "boom", To: &four})

	assert.Equal(t, count.Counts{"n": 5}, sum.Counts)
	assert.Equal(t, "failed", sum.Outcome)
	assert.Equal(t, "boom", sum.Error)
	assert.Equal(t, 4, sum.LayoutTo)
}
