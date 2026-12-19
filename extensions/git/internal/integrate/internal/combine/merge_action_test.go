package combine_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeActionCase struct {
	name     string
	call     invocation.Call
	values   string
	conflict bool
	reply    string
	Kind     problem.ErrorKind
	Chosen   plan.Strategy
}

func (tc mergeActionCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.SetOutcome(plan.Outcome{ConflictsPending: tc.conflict})
	result, err := fake.Invoke(t, w, "git.merge", tc.call, tc.values)
	if tc.Kind != "" {
		fake.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Value != tc.reply {
		t.Fatalf("reply = %q, want %q", result.Value, tc.reply)
	}
	if len(w.Merges()) != 1 || w.Merges()[0].Strategy != tc.Chosen {
		t.Fatalf("merges = %+v, want one with strategy %q", w.Merges(), tc.Chosen)
	}
}

func TestMergeAction(t *testing.T) {
	cases := []mergeActionCase{
		{
			name:   "the stored strategy when the page sends none",
			call:   invocation.Call{FolderKey: fake.CKey},
			values: `{"workspace":"f1"}`,
			reply:  `{"conflictsPending":false}`,
			Chosen: plan.StrategySquash,
		},
		{
			name:     "a chosen strategy and its conflicts",
			call:     invocation.Call{FolderKey: fake.CKey, OwnedFolder: fake.CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			reply:    `{"conflictsPending":true}`,
			Chosen:   plan.StrategyRebase,
		},
		{name: "a row with no parent", call: invocation.Call{FolderKey: fake.RepoKey}, values: `{"workspace":"f1"}`, Kind: problem.KindRefused},
		{name: "malformed values", call: invocation.Call{FolderKey: fake.CKey}, values: `{`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
