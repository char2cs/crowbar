package worktree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestCreateCutsANewBranchFromTheParent(t *testing.T) {
	r := newRig(t)
	tip := r.git("rev-parse", mainBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), "feat/new", worktree.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{StartSha: tip, CreatedBranch: true})
	requireEqual(t, r.branchOf(r.path("wt")), "feat/new")
}

func TestCreateCutsFromTheOriginTipWhenTheParentIsOnOrigin(t *testing.T) {
	r := newRigWithOrigin(t)
	r.advanceOrigin("moved on")
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), "feat/new", worktree.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.StartSha, r.git("rev-parse", "origin/main"))
}

func TestCreateOnAnExistingOriginBranchChecksItOutTracking(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, worktree.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.StartSha, r.git("rev-parse", "origin/feat"))
	requireEqual(t, added.CreatedBranch, true)
	requireEqual(t, r.config("branch.feat.remote"), "origin")
	requireEqual(t, r.config("branch.feat.merge"), "refs/heads/feat")
}

func TestCreateOnATakenNameIsBranchExists(t *testing.T) {
	r := newRig(t)
	r.git("branch", featBranch)
	_, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, worktree.Parent{Branch: mainBranch})
	requireKind[*worktree.BranchExistsError](t, err)
}

func TestCreateFreesABranchTheMainCheckoutHolds(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("checkout", "--quiet", featBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, worktree.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.Detached, true)
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
	requireEqual(t, r.branchOf(r.repo.Dir()), "HEAD")
}

func TestCreateSwitchesTheMainCheckoutBackWhenTheSecondAddFails(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("checkout", "--quiet", featBranch)
	blocked := r.path("blocked")
	requireNoError(t, os.MkdirAll(blocked, 0o750))
	requireNoError(t, os.WriteFile(filepath.Join(blocked, "file"), []byte("x"), 0o600))
	_, err := r.service.Create(r.repo.Dir(), blocked, featBranch, worktree.Parent{Branch: mainBranch})
	requireKind[*worktree.BranchExistsError](t, err)
	requireEqual(t, r.branchOf(r.repo.Dir()), featBranch)
}

func TestCreateLeavesABranchAnotherWorktreeHoldsAlone(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("worktree", "add", "--quiet", r.path("held"), featBranch)
	_, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, worktree.Parent{Branch: mainBranch})
	requireKind[*worktree.BranchExistsError](t, err)
	requireEqual(t, r.branchOf(r.repo.Dir()), mainBranch)
}

func TestCreateReportsAFailingRemoteLookup(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return failReply(128, "fatal: broken")
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots).Create("/repo", "/wt", "x", worktree.Parent{Branch: "main"})
	requireErrorContains(t, err, "worktree: create:")
}
