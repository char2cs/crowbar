package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/fault"
)

func TestBranchNotFoundErrorNamesTheRef(t *testing.T) {
	err := &fault.BranchNotFoundError{Ref: "origin/gone"}
	requireEqual(t, err.Error(), "branch not found: origin/gone")
}
