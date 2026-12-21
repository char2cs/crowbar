package vcs_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type addCase struct {
	name     string
	add      func(w *vcs.Worktrees, repo string, path string) error
	wantCall string
}

func (tc addCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	worktrees := &vcs.Worktrees{Git: &vcs.Exec{Exec: repo.Process()}}
	path := filepath.Join(t.TempDir(), "wt")
	if err := tc.add(worktrees, repo.Dir(), path); err != nil {
		t.Fatal(err)
	}
	if len(worktrees.Calls) != 1 || worktrees.Calls[0] != tc.wantCall {
		t.Fatalf("calls = %v", worktrees.Calls)
	}
}

func TestWorktreesAddThroughGit(t *testing.T) {
	cases := []addCase{
		{
			name: "create a branch from the parent",
			add: func(
				w *vcs.Worktrees,
				repo string,
				path string,
			) error {
				return w.Create(repo, path, "feat", lineage.Parent{})
			},
			wantCall: "create feat",
		},
		{
			name: "add a branch at a start point",
			add: func(
				w *vcs.Worktrees,
				repo string,
				path string,
			) error {
				return w.AddBranch(repo, path, "feat", "HEAD")
			},
			wantCall: "add-branch feat HEAD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
