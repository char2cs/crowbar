package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	domainmerge "github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type mergeCase struct {
	name    string
	key     string
	outcome domainmerge.Outcome
	failed  bool
}

func TestServiceMerge(t *testing.T) {
	cases := []mergeCase{
		{name: "a branch merging into its parent", key: fake.AKey, outcome: domainmerge.Outcome{ParentTip: "tip"}},
		{name: "a merge that leaves conflicts", key: fake.AKey, outcome: domainmerge.Outcome{ConflictsPending: true}},
		{name: "a row that does not exist", key: "wt:nope", failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc mergeCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.SetOutcome(tc.outcome)
	result, err := w.Service().Merge(integrate.MergeRequest{Space: fake.Space, Key: tc.key})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if tc.failed {
		return
	}
	want := integrate.MergeResult{ConflictsPending: tc.outcome.ConflictsPending, ParentTip: tc.outcome.ParentTip}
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
		{name: "a branch moved under another", key: fake.CKey, to: fake.AKey, moves: []string{"wt:c>wt:a"}},
		{name: "a row that does not exist", key: "wt:nope", to: fake.AKey, failed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc reparentCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Script("/w/c", "base-tip", "merge-base", "tip-a", "feat/c")
	_, err := w.Service().Reparent(integrate.ReparentRequest{Space: fake.Space, Key: tc.key, ToOwnedKey: tc.to})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.Moves(), tc.moves) {
		t.Fatalf("moves = %v, want %v", w.Moves(), tc.moves)
	}
}
