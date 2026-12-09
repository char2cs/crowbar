package branchout_test

import "testing"

const (
	namedText = `Scheduled: when this turn ends, this conversation continues on a new branch "fix-login".`
	generated = "Scheduled: when this turn ends, this conversation continues on a new branch with a " +
		"generated name. Rename it with set_branch_name to a short descriptive one."
)

type scheduling struct {
	name     string
	args     string
	branch   string
	wantText string
}

func TestBranchOutSchedulesTheCut(t *testing.T) {
	tests := []scheduling{
		{name: "named", args: `{"name":"fix-login"}`, branch: "fix-login", wantText: namedText},
		{name: "generated", args: `{}`, branch: "chat-aaaa1111", wantText: generated},
		{name: "no arguments at all", args: "", branch: "chat-aaaa1111", wantText: generated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireScheduled(t, tt)
		})
	}
}

func requireScheduled(
	t *testing.T,
	tt scheduling,
) {
	t.Helper()
	r := newRig(t)
	outcome, err := r.service.BranchOut(r.call(), tt.args)
	if err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	requireEqual(t, outcome.Result.Text, tt.wantText)
	requireEqual(t, outcome.Result.IsError, false)
	r.requireQueued(tt.branch)
}
