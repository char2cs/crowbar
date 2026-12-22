package move_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

type reparentCase struct {
	Name    string
	edit    string
	pending bool
	moved   bool
}

func (tc reparentCase) Run(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	base := f.In(f.Parent(), "rev-parse", "HEAD")
	f.Commit(f.Child(), tc.edit, "child\n")
	f.In(f.Parent(), "checkout", "-q", "-b", "other")
	f.Commit(f.Parent(), "a.txt", "other\n")
	tip := f.In(f.Parent(), "rev-parse", "HEAD")
	outcome, err := f.Service().Reparent(move.ReparentRequest{
		Dir:    f.Child(),
		NewTip: tip,
		Base:   base,
		Branch: mergescript.FeatBranch,
	})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if outcome.ConflictsPending != tc.pending {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.pending)
	}
	f.RequireClean(f.Child())
	if branch := f.In(f.Child(), "symbolic-ref", "--short", "HEAD"); branch != mergescript.FeatBranch {
		t.Fatalf("child on %q", branch)
	}
	if tc.moved {
		f.In(f.Child(), "merge-base", "--is-ancestor", tip, mergescript.FeatBranch)
	}
}

func TestReparent(t *testing.T) {
	cases := []reparentCase{
		{Name: "replays the child onto the new parent", edit: "b.txt", moved: true},
		{Name: "a conflicting replay is aborted and the move stands", edit: "a.txt", pending: true},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
