package worktree_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestPruneDropsWorktreesWhoseDirectoryIsGone(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("one"))
	requireNoError(t, os.RemoveAll(r.path("one")))
	before, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, before[1].Prunable, true)
	requireNoError(t, r.service.Prune(r.repo.Dir()))
	after, err := r.service.List(r.repo.Dir())
	requireNoError(t, err)
	requireEqual(t, len(after), 1)
}

func TestPruneReportsGitFailure(t *testing.T) {
	runner := &scriptedRunner{reply: func(worktree.Request) worktree.Result {
		return failReply(128, "fatal: no repo")
	}}
	err := worktree.New(runner, &recorder{}, noRoots).Prune("/repo")
	requireKind[*worktree.GitError](t, err)
}
