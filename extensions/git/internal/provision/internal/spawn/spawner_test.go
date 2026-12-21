package spawn_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	call.PendingThreadID = ""
	_, err := r.NewThread(call, rig.NewBranchValues)
	rig.RequireKind(t, err, problem.KindInvalid)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

type newThreadOnANewBranchCreatesAReadyWorktreeCase struct {
	name       string
	values     string
	wantBranch string
}

func (tc newThreadOnANewBranchCreatesAReadyWorktreeCase) run(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := r.NewThread(r.Call(), tc.values)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(rig.FolderOf(t, result))
	rig.RequireEqual(t, folder.Spec.State.Phase, "ready")
	rig.RequireEqual(t, folder.Spec.Style.Label, tc.wantBranch)
	rig.RequireEqual(t, *folder.Spec.ForThread, rig.ThreadID)
	rig.RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), tc.wantBranch)
}

func TestNewThreadOnANewBranchCreatesAReadyWorktree(t *testing.T) {
	cases := []newThreadOnANewBranchCreatesAReadyWorktreeCase{
		{name: "named branch", values: rig.NewBranchValues, wantBranch: rig.FeatBranch},
		{name: "generated branch", values: `{"where":"new-branch"}`, wantBranch: "chat-aaaa1111"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
