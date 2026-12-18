package combine_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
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
	w := rootfix.NewWorld()
	w.Outcome.ConflictsPending = tc.conflict
	result, err := rootfix.Invoke(t, w, "git.merge", tc.call, tc.values)
	if tc.Kind != "" {
		rootfix.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Value != tc.reply {
		t.Fatalf("reply = %q, want %q", result.Value, tc.reply)
	}
	if len(w.Merges) != 1 || w.Merges[0].Strategy != tc.Chosen {
		t.Fatalf("merges = %+v, want one with strategy %q", w.Merges, tc.Chosen)
	}
}

func TestMergeAction(t *testing.T) {
	cases := []mergeActionCase{
		{
			name:   "the stored strategy when the page sends none",
			call:   invocation.Call{FolderKey: rootfix.CKey},
			values: `{"workspace":"f1"}`,
			reply:  `{"conflictsPending":false}`,
			Chosen: plan.StrategySquash,
		},
		{
			name:     "a chosen strategy and its conflicts",
			call:     invocation.Call{FolderKey: rootfix.CKey, OwnedFolder: rootfix.CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			reply:    `{"conflictsPending":true}`,
			Chosen:   plan.StrategyRebase,
		},
		{name: "a row with no parent", call: invocation.Call{FolderKey: rootfix.RepoKey}, values: `{"workspace":"f1"}`, Kind: problem.KindRefused},
		{name: "malformed values", call: invocation.Call{FolderKey: rootfix.CKey}, values: `{`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
