package plan_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

func TestDiscardPlanVisitsEachFolderOnce(t *testing.T) {
	all := []tree.Folder{
		{Key: "a", Kind: tree.KindWorktree, Parent: "b"},
		{Key: "b", Kind: tree.KindWorktree, Parent: "a"},
	}
	got, err := plan.DiscardPlan(all, "a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"b", "a"}; !slices.Equal(keysOf(got.Scope), want) {
		t.Fatalf("Scope = %v, want %v", keysOf(got.Scope), want)
	}
}
