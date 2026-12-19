package row_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestFolderViewListDescribesEveryFolder(t *testing.T) {
	r := rig.New(t)
	key, path := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Seed("user:1", key, "/somewhere", "")
	stored, _ := r.Host.Folders.Find(rig.SpaceID, key)
	stored.Spec.State = domainfolder.FolderState{Phase: domainfolder.PhaseBusy}
	if _, err := r.Host.Folders.Upsert(stored.Spec, nil); err != nil {
		t.Fatalf("busy: %v", err)
	}
	r.Locks.Refused[key] = true
	listed, err := r.Deps().Folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	byKey := map[string]schedule.Folder{}
	for _, entry := range listed {
		entry.ID = ""
		byKey[entry.Key] = entry
	}
	want := map[string]schedule.Folder{
		r.RepoKey(): {Key: r.RepoKey(), Kind: schedule.KindRepo, Root: r.Repo.Dir(), Path: r.Repo.Dir(), Branch: rig.MainBranch},
		key:         {Key: key, Parent: r.RepoKey(), Kind: schedule.KindWorktree, Root: r.Repo.Dir(), Path: path, Branch: rig.FeatBranch, Locked: true, Busy: true},
		"user:1":    {Key: "user:1", Parent: key, Path: "/somewhere"},
	}
	rig.RequireEqual(t, len(byKey), len(want))
	for name, expected := range want {
		rig.RequireEqual(t, byKey[name], expected)
	}
}

func TestFolderViewListCarriesTheHostID(t *testing.T) {
	r := rig.New(t)
	stored, _ := r.Host.Folders.Find(rig.SpaceID, r.RepoKey())
	listed, err := r.Deps().Folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	rig.RequireEqual(t, listed[0].ID, stored.ID)
}

func TestFolderViewListGivesAPlaceholderItsBranchButNoKind(t *testing.T) {
	r := rig.New(t)
	key := owner.BranchKey(r.Repo.Dir(), "held")
	r.Seed(key, r.RepoKey(), "", "")
	listed, err := r.Deps().Folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range listed {
		if entry.Key == key {
			rig.RequireEqual(t, [2]string{string(entry.Kind), entry.Branch}, [2]string{"", "held"})
		}
	}
}

func TestFolderViewListReportsFailures(t *testing.T) {
	r := rig.New(t)
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.Deps().Folders.List(rig.SpaceID); err == nil {
		t.Fatal("List ignored a host failure")
	}
	r.Locks.Failure = errors.New("boom")
	if _, err := r.Deps().Folders.List(rig.SpaceID); err == nil {
		t.Fatal("List ignored a lock check failure")
	}
}

func TestFolderViewReparentMovesTheHostFolder(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, "")
	if err := r.Deps().Folders.Reparent(rig.SpaceID, key, r.RepoKey()); err != nil {
		t.Fatalf("Reparent: %v", err)
	}
	stored, _ := r.Host.Folders.Find(rig.SpaceID, key)
	rig.RequireEqual(t, *stored.Spec.Parent, r.RepoKey())
	if err := r.Deps().Folders.Reparent(rig.SpaceID, "missing", r.RepoKey()); err == nil {
		t.Fatal("Reparent of a missing folder succeeded")
	}
}
