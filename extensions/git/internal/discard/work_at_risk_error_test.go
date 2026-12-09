package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestWorkAtRiskErrorLeadsWithTheReasonAndTheSummedCounts(t *testing.T) {
	err := discard.WorkAtRiskError{Risks: []discard.BranchRisk{
		{Branch: "a", Risk: discard.Risk{UncommittedFiles: 1}},
		{Branch: "b", Risk: discard.Risk{UnmergedCommits: 2}},
	}}
	if got, want := err.Error(), "work-at-risk 1 uncommitted file · 2 unmerged commits"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
