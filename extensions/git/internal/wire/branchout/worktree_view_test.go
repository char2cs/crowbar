package branchout_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestWorktreeViewAddBranchReturnsTheStartCommit(t *testing.T) {
	r := newRig(t)
	path := filepath.Join(r.t.TempDir(), "feat")
	sha, err := r.deps().Worktrees.AddBranch(r.repo.Dir(), path, "feat", "HEAD")
	if err != nil {
		t.Fatalf("AddBranch: %v", err)
	}
	requireEqual(t, sha, r.repo.Git("rev-parse", "HEAD"))
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	if _, err = r.deps().Worktrees.AddBranch(r.repo.Dir(), filepath.Join(path, "other"), "feat", "HEAD"); err == nil {
		t.Fatal("AddBranch of an existing branch succeeded")
	}
}

func TestWorktreeViewRemoveDropsTheCheckout(t *testing.T) {
	r := newRig(t)
	path := filepath.Join(filepath.Dir(r.t.TempDir()), "gone")
	r.repo.Git("worktree", "add", path, "-b", "gone")
	r.deps().Worktrees.Remove(r.repo.Dir(), path)
	requireEqual(t, strings.Contains(r.repo.Git("worktree", "list"), path), false)
}
