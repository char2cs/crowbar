package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
)

func TestActionErrorSurfacesARefusalWithItsReason(t *testing.T) {
	err := rig.Invoke(t, rig.New(t), keeper.ActionLock, invocation.Call{FolderKey: rig.RepoFolderKey})
	rig.RequireEqual(t, problem.AsError(err).Message, "The project's home checkout has no branch to lock.")
}
