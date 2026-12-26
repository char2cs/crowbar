package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestActionErrorSurfacesARefusalWithItsReason(t *testing.T) {
	err := lockhost.Invoke(t, lockhost.New(t), keeper.ActionLock, invocation.Call{FolderKey: lockhost.RepoFolderKey})
	assertion.RequireEqual(t, problem.AsError(err).Message, "The project's home checkout has no branch to lock.")
}
