package spawn_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
)

type unownedCase struct {
	name   string
	Key    string
	values string
}

func (tc unownedCase) run(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	call.FolderKey = tc.Key
	_, err := r.NewThread(call, tc.values)
	RequireKind(t, err, problem.KindInvalid)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadThisWorktreeTouchesNothing(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := r.NewThread(r.Call(), "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	RequireEqual(t, FolderOf(t, result), r.RepoKey())
	RequireEqual(t, len(r.Host.Operations.Started()), 0)
	RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
	RequireEqual(t, r.AddCalls(), 0)
}

func TestNewThreadWithoutOwnedRowIsInvalid(t *testing.T) {
	cases := []unownedCase{
		{name: "space level this worktree", Key: "", values: ""},
		{name: "space level new branch", Key: "", values: NewBranchValues},
		{name: "user folder this worktree", Key: "user:folder", values: ""},
		{name: "user folder new branch", Key: "user:folder", values: NewBranchValues},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadImportDelegates(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := r.NewThread(r.Call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	RequireEqual(t, FolderOf(t, result), "imported")
	want := []intake.ImportRequest{{Branch: "feature/tax", Lock: true}}
	if !slices.Equal(r.Importer.Requests, want) {
		t.Fatalf("requests = %v, want %v", r.Importer.Requests, want)
	}
}

func TestNewThreadImportNeedsABranch(t *testing.T) {
	r := NewRig(t, fake.NewRepo(t), t.TempDir())
	_, err := r.NewThread(r.Call(), `{"where":"import"}`)
	RequireKind(t, err, problem.KindInvalid)
	RequireEqual(t, len(r.Importer.Requests), 0)
}

func TestNewThreadWithRetryOfRepairsInPlace(t *testing.T) {
	f := FailedFolder(t, fake.NewRepo(t), t.TempDir())
	result, err := f.R.NewThread(f.Call(f.State()), NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	RequireEqual(t, FolderOf(t, result), f.Key)
	RequireEqual(t, f.R.Folder(f.Key).Spec.State.Phase, "ready")
}
