package merge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type reparentCase struct {
	name    string
	edit    string
	pending bool
	moved   bool
}

func (tc reparentCase) run(t *testing.T) {
	f := newFixture(t)
	base := f.in(f.parent(), "rev-parse", "HEAD")
	f.commit(f.child, tc.edit, "child\n")
	f.in(f.parent(), "checkout", "-q", "-b", "other")
	f.commit(f.parent(), "a.txt", "other\n")
	tip := f.in(f.parent(), "rev-parse", "HEAD")
	outcome, err := f.service.Reparent(merge.ReparentRequest{
		Dir:    f.child,
		NewTip: tip,
		Base:   base,
		Branch: featBranch,
	})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if outcome.ConflictsPending != tc.pending {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.pending)
	}
	f.requireClean(f.child)
	if branch := f.in(f.child, "symbolic-ref", "--short", "HEAD"); branch != featBranch {
		t.Fatalf("child on %q", branch)
	}
	if tc.moved {
		f.in(f.child, "merge-base", "--is-ancestor", tip, featBranch)
	}
}

func TestReparent(t *testing.T) {
	cases := []reparentCase{
		{name: "replays the child onto the new parent", edit: "b.txt", moved: true},
		{name: "a conflicting replay is aborted and the move stands", edit: "a.txt", pending: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
