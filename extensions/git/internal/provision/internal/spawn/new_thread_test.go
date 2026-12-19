package spawn_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
)

type unownedCase struct {
	name   string
	Key    string
	values string
}

func (tc unownedCase) run(t *testing.T) {
	r := rig.NewRig(t)
	call := r.Call()
	call.FolderKey = tc.Key
	_, err := r.Service.NewThread(call, tc.values)
	rig.RequireKind(t, err, problem.KindInvalid)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadThisWorktreeTouchesNothing(t *testing.T) {
	r := rig.NewRig(t)
	result, err := r.Service.NewThread(r.Call(), "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, result), r.RepoKey())
	rig.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
	rig.RequireEqual(t, r.AddCalls(), 0)
}

func TestNewThreadWithoutOwnedRowIsInvalid(t *testing.T) {
	cases := []unownedCase{
		{name: "space level this worktree", Key: "", values: ""},
		{name: "space level new branch", Key: "", values: rig.NewBranchValues},
		{name: "user folder this worktree", Key: "user:folder", values: ""},
		{name: "user folder new branch", Key: "user:folder", values: rig.NewBranchValues},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := rig.NewRig(t)
	call := r.Call()
	call.PendingThreadID = ""
	_, err := r.Service.NewThread(call, rig.NewBranchValues)
	rig.RequireKind(t, err, problem.KindInvalid)
	rig.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadImportDelegates(t *testing.T) {
	r := rig.NewRig(t)
	result, err := r.Service.NewThread(r.Call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, result), "imported")
	want := []intake.ImportRequest{{Branch: "feature/tax", Lock: true}}
	if !slices.Equal(r.Importer.Requests, want) {
		t.Fatalf("requests = %v, want %v", r.Importer.Requests, want)
	}
}

func TestNewThreadImportNeedsABranch(t *testing.T) {
	r := rig.NewRig(t)
	_, err := r.Service.NewThread(r.Call(), `{"where":"import"}`)
	rig.RequireKind(t, err, problem.KindInvalid)
	rig.RequireEqual(t, len(r.Importer.Requests), 0)
}

func TestNewThreadWithRetryOfRepairsInPlace(t *testing.T) {
	f := rig.FailedFolder(t)
	result, err := f.R.Service.NewThread(f.Call(f.State()), rig.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rig.RequireEqual(t, rig.FolderOf(t, result), f.Key)
	rig.RequireEqual(t, f.R.Folder(f.Key).Spec.State.Phase, "ready")
}

func TestNewThreadFolderResultCodec(t *testing.T) {
	result, err := where.FolderResult("wt-1")
	if err != nil {
		t.Fatalf("folder result: %v", err)
	}
	rig.RequireEqual(t, result.Value, `{"folder":"wt-1"}`)
}
