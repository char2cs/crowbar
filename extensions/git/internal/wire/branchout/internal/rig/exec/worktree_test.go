package exec

import (
	"testing"

	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestWorktreeRunnerListsTheRepoWorktrees(t *testing.T) {
	repo := fake.NewRepo(t)
	result, err := Worktree{Git: Git{Exec: repo.Process()}}.Run(port.Request{Cwd: repo.Dir(), Args: []string{"worktree", "list"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("got %v, want %v", result.ExitCode, 0)
	}
	if result.Stdout == "" {
		t.Fatal("worktree list printed nothing")
	}
}
