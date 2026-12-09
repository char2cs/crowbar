package worktree_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestAddBranchCutsTheBranchAtTheResolvedStart(t *testing.T) {
	r := newRig(t)
	tip := r.git("rev-parse", mainBranch)
	added, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), "feat/x", mainBranch)
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{StartSha: tip, CreatedBranch: true})
	requireEqual(t, r.branchOf(r.path("wt")), "feat/x")
	requireEqual(t, r.git("rev-parse", "feat/x"), tip)
}

func TestAddBranchOnATakenNameIsBranchExists(t *testing.T) {
	r := newRig(t)
	r.git("branch", featBranch)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), featBranch, mainBranch)
	exists := requireAs[*worktree.BranchExistsError](t, err)
	requireEqual(t, exists.Branch, featBranch)
	requireErrorContains(t, err, "branch feat already exists")
	_, statErr := os.Stat(r.path("wt"))
	requireEqual(t, os.IsNotExist(statErr), true)
}

func TestAddBranchFailureOtherThanTakenStaysAGitError(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), "bad..name", mainBranch)
	requireKind[*worktree.GitError](t, err)
}
