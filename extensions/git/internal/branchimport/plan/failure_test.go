package plan_test

import (
	"errors"
	"testing"

	fault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
)

func TestRefusalCarriesTheReason(t *testing.T) {
	got := plan.Refusal("busy")
	if got.Reason != "busy" || got.Err == nil {
		t.Fatalf("Refusal = %+v", got)
	}
}

type reasonOfCase struct {
	name  string
	cause error
	want  string
}

func (tc reasonOfCase) run(t *testing.T) {
	if got := plan.ReasonOf(tc.cause, "feat"); got != tc.want {
		t.Fatalf("ReasonOf = %q, want %q", got, tc.want)
	}
}

func TestReasonOf(t *testing.T) {
	tests := []reasonOfCase{
		{name: "existing branch", cause: &fault.BranchExistsError{Branch: "feat", Cause: errors.New("x")}, want: "branch feat already exists"},
		{name: "other failure", cause: errors.New("boom"), want: "boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
