package worktree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestBranchNotFoundErrorNamesTheRef(t *testing.T) {
	err := &worktree.BranchNotFoundError{Ref: "origin/gone"}
	requireEqual(t, err.Error(), "branch not found: origin/gone")
}
