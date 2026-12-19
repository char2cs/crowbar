package spawn_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/retryfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/fixture/spawnfix"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/where"
)

type unownedCase struct {
	name   string
	Key    string
	values string
}

func (tc unownedCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	call := r.Call()
	call.FolderKey = tc.Key
	_, err := r.Service.NewThread(call, tc.values)
	rootfix.RequireKind(t, err, problem.KindInvalid)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadThisWorktreeTouchesNothing(t *testing.T) {
	r := rootfix.NewRig(t)
	result, err := r.Service.NewThread(r.Call(), "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, result), r.RepoKey())
	rootfix.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
	rootfix.RequireEqual(t, r.AddCalls(), 0)
}

func TestNewThreadWithoutOwnedRowIsInvalid(t *testing.T) {
	cases := []unownedCase{
		{name: "space level this worktree", Key: "", values: ""},
		{name: "space level new branch", Key: "", values: spawnfix.NewBranchValues},
		{name: "user folder this worktree", Key: "user:folder", values: ""},
		{name: "user folder new branch", Key: "user:folder", values: spawnfix.NewBranchValues},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadNeedsPendingThread(t *testing.T) {
	r := rootfix.NewRig(t)
	call := r.Call()
	call.PendingThreadID = ""
	_, err := r.Service.NewThread(call, spawnfix.NewBranchValues)
	rootfix.RequireKind(t, err, problem.KindInvalid)
	rootfix.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadImportDelegates(t *testing.T) {
	r := rootfix.NewRig(t)
	result, err := r.Service.NewThread(r.Call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, result), "imported")
	want := []intake.ImportRequest{{Branch: "feature/tax", Lock: true}}
	if !slices.Equal(r.Importer.Requests, want) {
		t.Fatalf("requests = %v, want %v", r.Importer.Requests, want)
	}
}

func TestNewThreadImportNeedsABranch(t *testing.T) {
	r := rootfix.NewRig(t)
	_, err := r.Service.NewThread(r.Call(), `{"where":"import"}`)
	rootfix.RequireKind(t, err, problem.KindInvalid)
	rootfix.RequireEqual(t, len(r.Importer.Requests), 0)
}

func TestNewThreadWithRetryOfRepairsInPlace(t *testing.T) {
	f := retryfix.FailedFolder(t)
	result, err := f.R.Service.NewThread(f.Call(f.State()), spawnfix.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	rootfix.RequireEqual(t, rootfix.FolderOf(t, result), f.Key)
	rootfix.RequireEqual(t, f.R.Folder(f.Key).Spec.State.Phase, "ready")
}

func TestNewThreadFolderResultCodec(t *testing.T) {
	result, err := where.FolderResult("wt-1")
	if err != nil {
		t.Fatalf("folder result: %v", err)
	}
	rootfix.RequireEqual(t, result.Value, `{"folder":"wt-1"}`)
}
