package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
)

func TestWorkAtRiskErrorLeadsWithTheReasonAndTheSummedCounts(t *testing.T) {
	err := fault.WorkAtRiskError{Risks: []risk.BranchRisk{
		{Branch: "a", Risk: risk.Risk{UncommittedFiles: 1}},
		{Branch: "b", Risk: risk.Risk{UnmergedCommits: 2}},
	}}
	if got, want := err.Error(), "work-at-risk 1 uncommitted file · 2 unmerged commits"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
