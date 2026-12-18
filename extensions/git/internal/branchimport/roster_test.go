package branchimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

func TestTheRosterCountsWorktreesAndHeldBranchesButNotTheRepoOrOtherRepos(t *testing.T) {
	w := newWorld()
	w.remote = []string{"feat/wt", "feat/held", "feat/other", "feat/free"}
	w.place("feat/wt", "repo:/work/app/wt:/elsewhere/wt")
	w.place("ignored label", "repo:/work/app/branch:feat/held")
	w.place("feat/other", "repo:/work/lib/wt:/elsewhere/other")
	w.place("feat/free", owner.RepoKey(repoPath))
	choices := choicesOf(t, w, repoKey)
	enabled := map[string]bool{}
	for _, entry := range choices {
		enabled[entry.Value] = entry.Enabled
	}
	expect(t, "worktree is taken", enabled["feat/wt"], false)
	expect(t, "held branch is taken", enabled["feat/held"], false)
	expect(t, "other repository's branch is free", enabled["feat/other"], true)
	expect(t, "repo row's label is not a branch", enabled["feat/free"], true)
}
