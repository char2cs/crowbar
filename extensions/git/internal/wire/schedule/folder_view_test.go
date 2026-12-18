package schedule_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestFolderViewListDescribesEveryFolder(t *testing.T) {
	r := newRig(t)
	key, path := r.branch(featBranch, r.repoKey())
	r.seed("user:1", key, "/somewhere", "")
	stored, _ := r.host.Folders.Find(spaceID, key)
	stored.Spec.State = folder.FolderState{Phase: folder.PhaseBusy}
	if _, err := r.host.Folders.Upsert(stored.Spec, nil); err != nil {
		t.Fatalf("busy: %v", err)
	}
	r.locks.refused[key] = true
	listed, err := r.deps().Folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	byKey := map[string]schedule.Folder{}
	for _, entry := range listed {
		entry.ID = ""
		byKey[entry.Key] = entry
	}
	want := map[string]schedule.Folder{
		r.repoKey(): {Key: r.repoKey(), Kind: schedule.KindRepo, Root: r.repo.Dir(), Path: r.repo.Dir(), Branch: mainBranch},
		key:         {Key: key, Parent: r.repoKey(), Kind: schedule.KindWorktree, Root: r.repo.Dir(), Path: path, Branch: featBranch, Locked: true, Busy: true},
		"user:1":    {Key: "user:1", Parent: key, Path: "/somewhere"},
	}
	requireEqual(t, len(byKey), len(want))
	for name, expected := range want {
		requireEqual(t, byKey[name], expected)
	}
}

func TestFolderViewListCarriesTheHostID(t *testing.T) {
	r := newRig(t)
	stored, _ := r.host.Folders.Find(spaceID, r.repoKey())
	listed, err := r.deps().Folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	requireEqual(t, listed[0].ID, stored.ID)
}

func TestFolderViewListGivesAPlaceholderItsBranchButNoKind(t *testing.T) {
	r := newRig(t)
	key := owner.BranchKey(r.repo.Dir(), "held")
	r.seed(key, r.repoKey(), "", "")
	listed, err := r.deps().Folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range listed {
		if entry.Key == key {
			requireEqual(t, [2]string{string(entry.Kind), entry.Branch}, [2]string{"", "held"})
		}
	}
}

func TestFolderViewListReportsFailures(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.deps().Folders.List(spaceID); err == nil {
		t.Fatal("List ignored a host failure")
	}
	r.locks.failure = errors.New("boom")
	if _, err := r.deps().Folders.List(spaceID); err == nil {
		t.Fatal("List ignored a lock check failure")
	}
}

func TestFolderViewReparentMovesTheHostFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, "")
	if err := r.deps().Folders.Reparent(spaceID, key, r.repoKey()); err != nil {
		t.Fatalf("Reparent: %v", err)
	}
	stored, _ := r.host.Folders.Find(spaceID, key)
	requireEqual(t, *stored.Spec.Parent, r.repoKey())
	if err := r.deps().Folders.Reparent(spaceID, "missing", r.repoKey()); err == nil {
		t.Fatal("Reparent of a missing folder succeeded")
	}
}
