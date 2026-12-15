package worktree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type holderCase struct {
	name   string
	branch string
	setup  func(r *rig) (path string)
	want   worktree.HolderKind
}

func (c holderCase) run(t *testing.T) {
	r := newRig(t)
	path := c.setup(r)
	holder, err := r.service.ResolveHolder(r.repo.Dir(), c.branch)
	requireNoError(t, err)
	requireEqual(t, holder, worktree.Holder{Kind: c.want, Path: path})
}

func TestResolveHolder(t *testing.T) {
	cases := []holderCase{
		{name: "nobody holds it", branch: "free", setup: func(*rig) string { return "" }, want: worktree.Free},
		{name: "the main checkout holds it", branch: mainBranch, setup: func(r *rig) string { return r.repo.Dir() }, want: worktree.HeldByHome},
		{name: "a worktree under a managed root", branch: featBranch, setup: func(r *rig) string {
			r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("wt"))
			return r.path("wt")
		}, want: worktree.HeldByManaged},
		{name: "a checkout outside every root", branch: featBranch, setup: func(r *rig) string {
			outside := filepath.Join(t.TempDir(), "outside")
			r.git("worktree", "add", "--quiet", "-b", featBranch, outside)
			return outside
		}, want: worktree.HeldByExternal},
		{name: "a sibling of a root is not under it", branch: featBranch, setup: func(r *rig) string {
			sibling := r.root + "-sibling"
			t.Cleanup(func() { _ = os.RemoveAll(sibling) })
			r.git("worktree", "add", "--quiet", "-b", featBranch, sibling)
			return sibling
		}, want: worktree.HeldByExternal},
		{name: "a gone worktree is pruned first", branch: featBranch, setup: func(r *rig) string {
			r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("gone"))
			requireNoError(t, os.RemoveAll(r.path("gone")))
			return ""
		}, want: worktree.Free},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestResolveHolderReportsAFailingListing(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[1] == "list" {
			return failReply(128, "fatal: broken")
		}
		return okReply("")
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots).ResolveHolder("/repo", "x")
	requireKind[*worktree.GitError](t, err)
}

func TestResolveHolderKeepsGoingWhenThePruneFails(t *testing.T) {
	log := &recorder{}
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		if req.Args[1] == "prune" {
			return failReply(128, "fatal: no prune")
		}
		return okReply("")
	}}
	holder, err := worktree.New(runner, log, noRoots).ResolveHolder("/repo", "x")
	requireNoError(t, err)
	requireEqual(t, holder.Kind, worktree.Free)
	requireEqual(t, log.mentions("prune dead worktree registrations"), true)
}
