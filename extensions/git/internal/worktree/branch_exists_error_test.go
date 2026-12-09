package worktree_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestBranchExistsErrorNamesTheBranchAndKeepsTheCause(t *testing.T) {
	cause := &worktree.GitError{Op: "worktree add branch", ExitCode: 128, Message: "fatal: exists"}
	err := &worktree.BranchExistsError{Branch: "feat/x", Cause: cause}
	requireEqual(t, err.Error(), "branch feat/x already exists: worktree add branch: exit 128: fatal: exists")
	requireEqual(t, errors.Is(err, cause), true)
}
