package worktree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func (r *rig) hasLocal(branch string) bool {
	r.t.Helper()
	exists, err := r.service.HasLocalBranch(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return exists
}

func (r *rig) hasTracking(branch string) bool {
	r.t.Helper()
	exists, err := r.service.HasTrackingBranch(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return exists
}

func (r *rig) onRemote(branch string) bool {
	r.t.Helper()
	onRemote, err := r.service.OnRemote(r.repo.Dir(), branch)
	requireNoError(r.t, err)
	return onRemote
}

type existsCase struct {
	name  string
	check func(r *rig) bool
	want  bool
}

func (c existsCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "local-only")
	requireEqual(t, c.check(r), c.want)
}

func TestBranchExists(t *testing.T) {
	cases := []existsCase{
		{name: "local branch present", check: func(r *rig) bool {
			return r.hasLocal("local-only")
		}, want: true},
		{name: "local branch absent", check: func(r *rig) bool {
			return r.hasLocal("nope")
		}},
		{name: "tracking branch present", check: func(r *rig) bool {
			return r.hasTracking(featBranch)
		}, want: true},
		{name: "tracking branch absent", check: func(r *rig) bool {
			return r.hasTracking("local-only")
		}},
		{name: "remote branch present", check: func(r *rig) bool {
			return r.service.HasRemoteBranch(r.repo.Dir(), featBranch)
		}, want: true},
		{name: "remote branch absent", check: func(r *rig) bool {
			return r.service.HasRemoteBranch(r.repo.Dir(), "local-only")
		}},
		{name: "on remote through the tracking ref", check: func(r *rig) bool {
			return r.onRemote(featBranch)
		}, want: true},
		{name: "on remote through ls-remote only", check: func(r *rig) bool {
			r.git("update-ref", "-d", "refs/remotes/origin/feat")
			return r.onRemote(featBranch)
		}, want: true},
		{name: "not on remote", check: func(r *rig) bool {
			return r.onRemote("local-only")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoteBranchCheckWithoutAnOriginIsFalse(t *testing.T) {
	r := newRig(t)
	requireEqual(t, r.service.HasRemoteBranch(r.repo.Dir(), mainBranch), false)
}

func TestBranchExistsPropagatesGitFailures(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return failReply(128, "fatal: broken")
	}}
	service := worktree.New(runner, &recorder{}, noRoots)
	_, localErr := service.HasLocalBranch("/repo", "x")
	_, onRemoteErr := service.OnRemote("/repo", "x")
	requireKind[*worktree.GitError](t, localErr)
	requireKind[*worktree.GitError](t, onRemoteErr)
}
