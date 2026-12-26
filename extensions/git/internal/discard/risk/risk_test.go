package risk_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
)

type riskCase struct {
	name string
	risk risk.Risk
	want string
	lost bool
}

func (tc riskCase) run(t *testing.T) {
	if got := tc.risk.Summary(); got != tc.want {
		t.Fatalf("summary = %q, want %q", got, tc.want)
	}
	if got := tc.risk.Lost(); got != tc.lost {
		t.Fatalf("lost = %v, want %v", got, tc.lost)
	}
}

func TestRiskSummaryPluralisesAndSkipsZeroCounts(t *testing.T) {
	cases := []riskCase{
		{name: "both", risk: risk.Risk{UncommittedFiles: 2, UnmergedCommits: 1}, want: "2 uncommitted files · 1 unmerged commit", lost: true},
		{name: "one file", risk: risk.Risk{UncommittedFiles: 1}, want: "1 uncommitted file", lost: true},
		{name: "commits only", risk: risk.Risk{UnmergedCommits: 3}, want: "3 unmerged commits", lost: true},
		{name: "none", risk: risk.Risk{}, want: "", lost: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRiskPlusAddsBothCounts(t *testing.T) {
	got := risk.Risk{UncommittedFiles: 1, UnmergedCommits: 2}.Plus(risk.Risk{UncommittedFiles: 3, UnmergedCommits: 4})
	if want := (risk.Risk{UncommittedFiles: 4, UnmergedCommits: 6}); got != want {
		t.Fatalf("plus = %+v, want %+v", got, want)
	}
}
