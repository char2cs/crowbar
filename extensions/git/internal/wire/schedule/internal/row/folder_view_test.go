package row_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func listedNear(
	t *testing.T,
	r *gitspace.Rig,
	key string,
) (byKey map[string]row.Folder) {
	t.Helper()
	listed, err := r.Deps().Folders.Near(planner.Space, key)
	if err != nil {
		t.Fatalf("near %s: %v", key, err)
	}
	byKey = map[string]row.Folder{}
	for _, entry := range listed {
		entry.ID = ""
		byKey[entry.Key] = entry
	}
	return byKey
}

func requireFolders(
	t *testing.T,
	got map[string]row.Folder,
	want ...row.Folder,
) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("folders = %+v, want %+v", got, want)
	}
	for _, expected := range want {
		if got[expected.Key] != expected {
			t.Fatalf("folder = %+v, want %+v", got[expected.Key], expected)
		}
	}
}

func TestNearDescribesTheRowsOfOneRepository(t *testing.T) {
	r := gitspace.New(t)
	key, path := r.AddBranch()
	r.Seed("user:1", key, "/somewhere")
	r.Seed(owner.RepoKey("/other"), "", "/other")
	held := owner.BranchKey(r.Repo.Dir(), "held")
	r.Seed(held, r.RepoKey(), "")
	own := filepath.Join(t.TempDir(), "moved")
	r.Repo.Git("worktree", "add", "--quiet", own, "-b", "moved")
	placed := owner.BranchKey(r.Repo.Dir(), "moved")
	r.Seed(placed, r.RepoKey(), own)
	stored, _ := r.Host.Folders.Find(planner.Space, key)
	stored.Spec.State = fakefolder.State{Phase: fakefolder.PhaseBusy}
	if _, err := r.Host.Folders.Upsert(stored.Spec, nil); err != nil {
		t.Fatalf("busy: %v", err)
	}
	r.Locks.Refused[key] = true
	root := r.Repo.Dir()

	got := listedNear(t, r, key)

	requireFolders(
		t, got,
		row.Folder{Key: r.RepoKey(), Kind: row.KindRepo, Root: root, Path: root, Branch: gitspace.Main},
		row.Folder{Key: key, Parent: r.RepoKey(), Kind: row.KindWorktree, Root: root, Path: path, Branch: gitspace.Branch, Locked: true, Busy: true},
		row.Folder{Key: held, Parent: r.RepoKey(), Root: root, Branch: "held"},
		row.Folder{Key: placed, Parent: r.RepoKey(), Kind: row.KindWorktree, Root: root, Path: own, Branch: "moved"},
	)
}

func TestNothingIsNearAFolderGitDoesNotKnow(t *testing.T) {
	r := gitspace.New(t)
	r.Seed("user:1", "", "/somewhere")
	requireFolders(t, listedNear(t, r, "user:1"))
	requireFolders(t, listedNear(t, r, "missing"))
}

func TestAnOutlineNeedsNoGit(t *testing.T) {
	r := gitspace.New(t)
	key, path := r.AddBranch()
	r.Locks.Refused[key] = true
	before := len(r.Repo.Process().Commands())
	listed, err := r.Deps().Folders.Outline(planner.Space)
	if err != nil || len(r.Repo.Process().Commands()) != before {
		t.Fatalf("outline: %v, ran %v", err, r.Repo.Process().Commands()[before:])
	}
	stored, _ := r.Host.Folders.Find(planner.Space, key)
	got, _ := row.ByKey(listed, key)
	if want := (row.Folder{ID: stored.ID, Key: key, Parent: r.RepoKey(), Kind: row.KindWorktree, Root: r.Repo.Dir(), Path: path, Locked: true}); got != want {
		t.Fatalf("outline = %+v, want %+v", got, want)
	}
}

func TestReadingFoldersReportsFailures(t *testing.T) {
	r := gitspace.New(t)
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.Deps().Folders.Near(planner.Space, r.RepoKey()); err == nil {
		t.Fatal("near ignored a host failure")
	}
	r.Locks.Failure = planner.ErrFault
	if _, err := r.Deps().Folders.Near(planner.Space, r.RepoKey()); err == nil {
		t.Fatal("near ignored a lock check failure")
	}
}

func TestReparentMovesTheHostFolder(t *testing.T) {
	r := gitspace.New(t)
	key, _ := r.AddBranch()
	r.Seed("base", "", "/base")
	if err := r.Deps().Folders.Reparent(planner.Space, key, "base"); err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if stored, _ := r.Host.Folders.Find(planner.Space, key); *stored.Spec.Parent != "base" {
		t.Fatalf("parent = %s", *stored.Spec.Parent)
	}
}
