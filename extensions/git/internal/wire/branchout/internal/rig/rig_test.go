package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestRigQueuesAMoveToANewWorktreeOfTheRepo(t *testing.T) {
	r := rig.New(t)
	key, path := r.Queue()
	rig.RequireEqual(t, key, owner.WorktreeKey(r.Repo.Dir(), path))
	rig.RequireEqual(t, r.Call().FolderKey, r.RepoKey())
	thread, err := r.Deps().Threads.Get(rig.ThreadID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	rig.RequireEqual(t, thread.PendingMove, key)
}
