package worktree_test

import "testing"

func TestDetachThenSwitchBack(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Detach(r.repo.Dir()))
	requireEqual(t, r.branchOf(r.repo.Dir()), "HEAD")
	requireNoError(t, r.service.Switch(r.repo.Dir(), mainBranch))
	requireEqual(t, r.branchOf(r.repo.Dir()), mainBranch)
}

func TestSwitchToAMissingBranchFails(t *testing.T) {
	r := newRig(t)
	requireErrorContains(t, r.service.Switch(r.repo.Dir(), "nope"), "switch: exit")
}

func TestDetachOutsideARepositoryFails(t *testing.T) {
	r := newRig(t)
	requireErrorContains(t, r.service.Detach(t.TempDir()), "switch --detach: exit")
}
