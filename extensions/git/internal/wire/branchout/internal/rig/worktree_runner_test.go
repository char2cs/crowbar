package rig

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestWorktreeRunnerListsTheRepoWorktrees(t *testing.T) {
	repo := fake.NewRepo(t)
	result, err := worktreeRunner{git: execGit{exec: repo.Process()}}.Run(worktree.Request{Cwd: repo.Dir(), Args: []string{"worktree", "list"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	RequireEqual(t, result.ExitCode, 0)
	RequireEqual(t, result.Stdout != "", true)
}
