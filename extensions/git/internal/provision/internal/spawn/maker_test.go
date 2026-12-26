package spawn_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type unownedCase struct {
	name   string
	Key    string
	values string
}

func (tc unownedCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	call := r.Call()
	call.FolderKey = tc.Key
	_, err := newThread(r, call, tc.values)
	provisionrig.RequireKind(t, err, problem.KindInvalid)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
}

func TestNewThreadThisWorktreeTouchesNothing(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := newThread(r, r.Call(), "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), r.RepoKey())
	assertion.RequireEqual(t, len(r.Host.Operations.Started()), 0)
	assertion.RequireEqual(t, len(r.Host.Folders.Allocations()), 0)
	assertion.RequireEqual(t, r.AddCalls(), 0)
}

func TestNewThreadStaysInABranchRowThatGotItsOwnFolder(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	key, _ := r.PlacedBranch()
	call := r.Call()
	call.FolderKey = key
	result, err := newThread(r, call, "")
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), key)
	assertion.RequireEqual(t, r.AddCalls(), 0)
}

func TestNewThreadWithoutOwnedRowIsInvalid(t *testing.T) {
	cases := []unownedCase{
		{name: "space level this worktree", Key: "", values: ""},
		{name: "space level new branch", Key: "", values: provisionrig.NewBranchValues},
		{name: "user folder this worktree", Key: "user:folder", values: ""},
		{name: "user folder new branch", Key: "user:folder", values: provisionrig.NewBranchValues},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewThreadImportDelegates(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	result, err := newThread(r, r.Call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), "imported")
	want := []intake.ImportRequest{{Branch: "feature/tax", Lock: true}}
	if !slices.Equal(r.Importer.Requests, want) {
		t.Fatalf("requests = %v, want %v", r.Importer.Requests, want)
	}
}

func TestNewThreadImportNeedsABranch(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	_, err := newThread(r, r.Call(), `{"where":"import"}`)
	provisionrig.RequireKind(t, err, problem.KindInvalid)
	assertion.RequireEqual(t, len(r.Importer.Requests), 0)
}

func TestNewThreadWithRetryOfRepairsInPlace(t *testing.T) {
	f := provisionrig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	result, err := newThread(f.R, f.Call(f.State()), provisionrig.NewBranchValues)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	assertion.RequireEqual(t, provisionrig.FolderOf(t, result), f.Key)
	assertion.RequireEqual(t, f.R.Folder(f.Key).Spec.State.Phase, "ready")
}
