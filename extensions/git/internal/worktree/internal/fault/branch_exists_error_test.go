package fault_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/internal/fault"
)

func TestBranchExistsErrorNamesTheBranchAndKeepsTheCause(t *testing.T) {
	cause := &fault.GitError{Op: "worktree add branch", ExitCode: 128, Message: "fatal: exists"}
	err := &fault.BranchExistsError{Branch: "feat/x", Cause: cause}
	requireEqual(t, err.Error(), "branch feat/x already exists: worktree add branch: exit 128: fatal: exists")
	requireEqual(t, errors.Is(err, cause), true)
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
