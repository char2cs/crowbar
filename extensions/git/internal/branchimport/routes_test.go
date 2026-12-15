package branchimport_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestActionsAreRouted(t *testing.T) {
	routes := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	expectDeep(t, "action ids", ids, []string{"git.detach", "git.remote-branches"})
}

func TestRoutedDetachRunsTheDetach(t *testing.T) {
	w := newWorld()
	w.hold(heldKey, folder.State{Phase: folder.PhaseFailed, Detail: "held"})
	w.holders[feature] = worktree.Holder{Kind: worktree.HeldByExternal, Path: heldInOne}
	if _, err := w.service().Actions()[branchimport.ActionDetach](call(heldKey), ""); err != nil {
		t.Fatalf("detach: %v", err)
	}
	expectDeep(t, "detached", w.detached, []string{heldInOne})
}

func TestRoutedRemoteBranchesListsTheChoices(t *testing.T) {
	w := newWorld()
	result, err := w.service().Actions()[branchimport.ActionRemoteBranches](call(repoKey), "")
	if err != nil {
		t.Fatalf("remote branches: %v", err)
	}
	expect(t, "answered", result.Value != "", true)
}
