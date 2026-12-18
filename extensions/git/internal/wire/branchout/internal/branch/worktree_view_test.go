package branch_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestWorktreeViewAddBranchReturnsTheStartCommit(t *testing.T) {
	r := rig.New(t)
	path := filepath.Join(r.T.TempDir(), "feat")
	sha, err := r.Deps().Worktrees.AddBranch(r.Repo.Dir(), path, "feat", "HEAD")
	if err != nil {
		t.Fatalf("AddBranch: %v", err)
	}
	rig.RequireEqual(t, sha, r.Repo.Git("rev-parse", "HEAD"))
	rig.RequireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	if _, err = r.Deps().Worktrees.AddBranch(r.Repo.Dir(), filepath.Join(path, "other"), "feat", "HEAD"); err == nil {
		t.Fatal("AddBranch of an existing branch succeeded")
	}
}

func TestWorktreeViewRemoveDropsTheCheckout(t *testing.T) {
	r := rig.New(t)
	path := filepath.Join(filepath.Dir(r.T.TempDir()), "gone")
	r.Repo.Git("worktree", "add", path, "-b", "gone")
	r.Deps().Worktrees.Remove(r.Repo.Dir(), path)
	rig.RequireEqual(t, strings.Contains(r.Repo.Git("worktree", "list"), path), false)
}
