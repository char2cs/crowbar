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
	if got.Reason != "busy" || len(got.Actions) != 2 || got.Err == nil {
		t.Fatalf("Refusal = %+v", got)
	}
}

func TestReasonOf(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{name: "existing branch", cause: &fault.BranchExistsError{Branch: "feat", Cause: errors.New("x")}, want: "branch feat already exists"},
		{name: "other failure", cause: errors.New("boom"), want: "boom"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := plan.ReasonOf(tc.cause, "feat"); got != tc.want {
				t.Fatalf("ReasonOf = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsRepair(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: plan.RetryAction, want: true},
		{id: plan.DetachAction, want: true},
		{id: "git.other", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			if got := plan.IsRepair(action.State{ID: tc.id}); got != tc.want {
				t.Fatalf("IsRepair(%q) = %v", tc.id, got)
			}
		})
	}
}
