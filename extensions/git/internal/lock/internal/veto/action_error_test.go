package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
)

func TestActionErrorSurfacesARefusalWithItsReason(t *testing.T) {
	err := testutil.Invoke(t, testutil.NewRig(t), keeper.ActionLock, invocation.Call{FolderKey: testutil.RepoFolderKey})
	testutil.RequireEqual(t, problem.AsError(err).Message, "The project's home checkout has no branch to lock.")
}
