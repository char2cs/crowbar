package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/integration"

	combine "github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"

	reparent "github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"

	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeCase struct {
	name    string
	key     string
	outcome plan.Outcome
	failed  bool
}

func TestServiceMerge(t *testing.T) {
	cases := []mergeCase{
		{name: "a branch merging into its parent", key: integration.AKey, outcome: plan.Outcome{ParentTip: "tip"}},
		{name: "a merge that leaves conflicts", key: integration.AKey, outcome: plan.Outcome{ConflictsPending: true}},
		{name: "a row that does not exist", key: "wt:nope", failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc mergeCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.SetOutcome(tc.outcome)
	w.Clash("/w/a", "main")
	result, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: tc.key})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if tc.failed {
		return
	}
	want := combine.MergeResult{ConflictsPending: tc.outcome.ConflictsPending, ParentTip: tc.outcome.ParentTip}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if len(w.Merges()) != 1 {
		t.Fatalf("merges = %v, want one", w.Merges())
	}
}

type reparentCase struct {
	name   string
	key    string
	to     string
	moves  []string
	failed bool
}

func TestServiceReparent(t *testing.T) {
	cases := []reparentCase{
		{name: "a branch moved under another", key: integration.CKey, to: integration.AKey, moves: []string{"wt:c>wt:a"}},
		{name: "a row that does not exist", key: "wt:nope", to: integration.AKey, failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc reparentCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Script("/w/c", "base-tip", "merge-base", "tip-a", "feat/c")
	_, err := w.Service().Reparent(reparent.Request{Space: integration.Space, Key: tc.key, ToOwnedKey: tc.to})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.Moves(), tc.moves) {
		t.Fatalf("moves = %v, want %v", w.Moves(), tc.moves)
	}
}
