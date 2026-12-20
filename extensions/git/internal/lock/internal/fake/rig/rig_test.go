package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
)

func TestRigProtectsAndUnlocksTheWorktreeFolder(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, rig.Protect(r.Service()))
	rig.RequireEqual(t, len(r.Badges()), 1)
	rig.RequireNoError(t, rig.Unlock(r.Service()))
	rig.RequireEqual(t, r.Host() != nil, true)
}

func TestFolderConstructorsCarryTheRigOwner(t *testing.T) {
	rig.RequireEqual(t, rig.Worktree().Owner, rig.OwnerKey)
	rig.RequireEqual(t, rig.OfKind(rig.Worktree().Kind).ID, rig.FolderID)
}
