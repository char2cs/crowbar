package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestActionErrorSurfacesARefusalWithItsReason(t *testing.T) {
	err := invoke(t, newRig(t), lock.ActionLock, guest.Call{FolderKey: repoFolderKey})
	requireEqual(t, guest.AsError(err).Message, "The project's home checkout has no branch to lock.")
}
