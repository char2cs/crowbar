package worktree_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestAddExistingChecksOutALocalBranch(t *testing.T) {
	r := newRig(t)
	r.git("branch", "dev")
	tip := r.git("rev-parse", "dev")
	added, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), "dev")
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{StartSha: tip})
	requireEqual(t, r.branchOf(r.path("wt")), "dev")
}

func TestAddExistingTracksOriginWhenTheBranchIsThere(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	originTip := r.git("rev-parse", "origin/"+featBranch)
	added, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{StartSha: originTip, CreatedBranch: true})
	requireEqual(t, r.config("branch.feat.remote"), "origin")
}

func TestAddExistingPrunesAGoneWorktreeHoldingTheBranch(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", "dev", r.path("old"))
	requireNoError(t, os.RemoveAll(r.path("old")))
	_, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), "dev")
	requireNoError(t, err)
	requireEqual(t, r.branchOf(r.path("wt")), "dev")
}

func TestAddExistingRefusesABranchAnotherCheckoutHolds(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), mainBranch)
	requireKind[*worktree.BranchExistsError](t, err)
	requireErrorContains(t, err, `worktree: add "main"`)
}

func TestAddExistingKeepsAnEmptyForkPointWhenTheTipIsUnreadable(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[0] == "rev-parse" || req.Args[0] == "show-ref" {
			return worktree.Result{ExitCode: 1}
		}
		return okReply("")
	}}
	log := &recorder{}
	added, err := worktree.New(runner, log, noRoots).AddExisting("/repo", "/wt", "dev")
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{})
	requireEqual(t, log.mentions("the fork point stays empty"), true)
}
