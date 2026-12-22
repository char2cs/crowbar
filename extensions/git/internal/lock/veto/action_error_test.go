package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func TestActionErrorSurfacesARefusalWithItsReason(t *testing.T) {
	err := Invoke(t, New(t), keeper.ActionLock, invocation.Call{FolderKey: RepoFolderKey})
	RequireEqual(t, problem.AsError(err).Message, "The project's home checkout has no branch to lock.")
}
