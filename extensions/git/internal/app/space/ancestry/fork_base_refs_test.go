package ancestry_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type baseRefsBaseCase struct {
	name string
	call invocation.Call
	want string
}

func TestBaseRefsBase(t *testing.T) {
	stack := newChangeStack(t)
	stack.world.SeedRepo(t)
	key, _ := stack.world.SeedWorktree(t, "feat")
	head := strings.TrimSpace(stack.world.Repo.Git("rev-parse", "HEAD"))
	tests := []baseRefsBaseCase{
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
	verify := func(
		t *testing.T,
		tc baseRefsBaseCase,
	) {
		got, err := stack.status.Base(tc.call)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("Base = %q, want %q", got, tc.want)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}
