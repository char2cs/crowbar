package provision_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const (
	newBranchValues = `{"where":"new-branch","name":"feat/x"}`
	featBranch      = "feat/x"
)

type unownedCase struct {
	name   string
	key    string
	values string
}

func (tc unownedCase) run(t *testing.T) {
	r := newRig(t)
	call := r.call()
	call.FolderKey = tc.key
	_, err := r.service.NewThread(call, tc.values)
	requireKind(t, err, guest.KindInvalid)
	requireEqual(t, len(r.host.Folders.Allocations()), 0)
}

func TestNewThreadThisWorktreeTouchesNothing(t *testing.T) {
	r := newRig(t)
	result, err := r.service.NewThread(r.call(), "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	requireEqual(t, folderOf(t, result), r.repoKey())
	requireEqual(t, len(r.host.Operations.Started()), 0)
	requireEqual(t, len(r.host.Folders.Allocations()), 0)
	requireEqual(t, r.addCalls(), 0)
}

func TestNewThreadWithoutOwnedRowIsInvalid(t *testing.T) {
	cases := []unownedCase{
		{name: "space level this worktree", key: "", values: ""},
		{name: "space level new branch", key: "", values: newBranchValues},
		{name: "user folder this worktree", key: "user:folder", values: ""},
		{name: "user folder new branch", key: "user:folder", values: newBranchValues},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := newRig(t)
	call := r.call()
	call.PendingThreadID = ""
	_, err := r.service.NewThread(call, newBranchValues)
	requireKind(t, err, guest.KindInvalid)
	requireEqual(t, len(r.host.Folders.Allocations()), 0)
}

func TestNewThreadImportDelegates(t *testing.T) {
	r := newRig(t)
	result, err := r.service.NewThread(r.call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	requireEqual(t, folderOf(t, result), "imported")
	want := []provision.ImportRequest{{Branch: "feature/tax", Lock: true}}
	if !slices.Equal(r.importer.requests, want) {
		t.Fatalf("requests = %v, want %v", r.importer.requests, want)
	}
}

func TestNewThreadImportNeedsABranch(t *testing.T) {
	r := newRig(t)
	_, err := r.service.NewThread(r.call(), `{"where":"import"}`)
	requireKind(t, err, guest.KindInvalid)
	requireEqual(t, len(r.importer.requests), 0)
}

func TestNewThreadWithRetryOfRepairsInPlace(t *testing.T) {
	f := failedFolder(t)
	result, err := f.r.service.NewThread(f.call(f.state()), newBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	requireEqual(t, folderOf(t, result), f.key)
	requireEqual(t, f.r.folder(f.key).Spec.State.Phase, "ready")
}

func TestNewThreadFolderResultCodec(t *testing.T) {
	result, err := provision.FolderResult("wt-1")
	if err != nil {
		t.Fatalf("folder result: %v", err)
	}
	requireEqual(t, result.Value, `{"folder":"wt-1"}`)
}
