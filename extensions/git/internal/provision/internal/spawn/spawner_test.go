package spawn_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	call.PendingThreadID = ""
	_, err := r.NewThread(call, NewBranchValues)
	RequireKind(t, err, problem.KindInvalid)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

type newThreadOnANewBranchCreatesAReadyWorktreeCase struct {
	name       string
	values     string
	wantBranch string
}

func (tc newThreadOnANewBranchCreatesAReadyWorktreeCase) run(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := r.NewThread(r.Call(), tc.values)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(FolderOf(t, result))
	RequireEqual(t, folder.Spec.State.Phase, "ready")
	RequireEqual(t, folder.Spec.Style.Label, tc.wantBranch)
	RequireEqual(t, *folder.Spec.ForThread, ThreadID)
	RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), tc.wantBranch)
}

func TestNewThreadOnANewBranchCreatesAReadyWorktree(t *testing.T) {
	cases := []newThreadOnANewBranchCreatesAReadyWorktreeCase{
		{name: "named branch", values: NewBranchValues, wantBranch: FeatBranch},
		{name: "generated branch", values: `{"where":"new-branch"}`, wantBranch: "chat-aaaa1111"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
