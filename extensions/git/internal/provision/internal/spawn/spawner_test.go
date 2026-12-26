package spawn_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	call.PendingThreadID = ""
	_, err := newThread(r, call, provisionrig.NewBranchValues)
	provisionrig.RequireKind(t, err, problem.KindInvalid)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadBranchesOffABranchRowThatGotItsOwnFolder(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	key, path := r.PlacedBranch()
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "only on the branch")
	call := r.Call()
	call.FolderKey = key
	result, err := newThread(r, call, `{"where":"new-branch","name":"child"}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(provisionrig.FolderOf(t, result))
	assertion.RequireEqual(t, *folder.Spec.Parent, key)
	assertion.RequireEqual(t, r.Repo.Git("rev-parse", "child"), r.Repo.Git("rev-parse", provisionrig.FeatBranch))
}

type newThreadOnANewBranchCreatesAReadyWorktreeCase struct {
	name       string
	values     string
	wantBranch string
}

func (tc newThreadOnANewBranchCreatesAReadyWorktreeCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := newThread(r, r.Call(), tc.values)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	folder := r.Folder(provisionrig.FolderOf(t, result))
	assertion.RequireEqual(t, folder.Spec.State.Phase, "ready")
	assertion.RequireEqual(t, folder.Spec.Style.Label, tc.wantBranch)
	assertion.RequireEqual(t, *folder.Spec.ForThread, provisionrig.ThreadID)
	assertion.RequireEqual(t, r.Repo.Git("-C", *folder.Spec.Path, "symbolic-ref", "--short", "HEAD"), tc.wantBranch)
}

func TestNewThreadOnANewBranchCreatesAReadyWorktree(t *testing.T) {
	cases := []newThreadOnANewBranchCreatesAReadyWorktreeCase{
		{name: "named branch", values: provisionrig.NewBranchValues, wantBranch: provisionrig.FeatBranch},
		{name: "generated branch", values: `{"where":"new-branch"}`, wantBranch: "chat-aaaa1111"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
