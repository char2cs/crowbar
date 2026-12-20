package plan_test

import (
	"errors"
	"testing"

	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	fault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
)

func TestRefusalCarriesTheReasonAndActions(t *testing.T) {
	got := plan.Refusal("busy", plan.RetryAction, plan.DetachAction)
	failed := got.Reason != "busy" || len(got.Actions) != 2 || got.Err == nil
	if failed {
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

type isRepairCase struct {
	id   string
	want bool
}

func (tc isRepairCase) run(t *testing.T) {
	if got := plan.IsRepair(action.State{ID: tc.id}); got != tc.want {
		t.Fatalf("IsRepair(%q) = %v", tc.id, got)
	}
}

func TestIsRepair(t *testing.T) {
	tests := []isRepairCase{
		{id: plan.RetryAction, want: true},
		{id: plan.DetachAction, want: true},
		{id: "git.other", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.id, tc.run)
	}
}
