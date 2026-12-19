package space_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func TestBaseRefsBase(t *testing.T) {
	stack := newChangeStack(t)
	stack.world.SeedRepo(t)
	key, _ := stack.world.SeedWorktree(t, "feat")
	head := strings.TrimSpace(stack.world.Repo.Git("rev-parse", "HEAD"))
	tests := []struct {
		name string
		call invocation.Call
		want string
	}{
		{
			name: "worktree forks at its parent's commit",
			call: invocation.Call{FolderKey: key, CWD: world.WorktreePath(key)},
			want: head,
		},
		{
			name: "owned folder wins over the folder key",
			call: invocation.Call{FolderKey: "plain", OwnedFolder: key, CWD: world.WorktreePath(key)},
			want: head,
		},
		{
			name: "folder without an owned parent falls back to HEAD",
			call: invocation.Call{FolderKey: stack.world.RepoKey(), CWD: stack.world.Repo.Dir()},
			want: "HEAD",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := stack.status.Base(tc.call)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("Base = %q, want %q", got, tc.want)
			}
		})
	}
}
