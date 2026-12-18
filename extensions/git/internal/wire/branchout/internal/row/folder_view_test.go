package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

func TestFolderViewUpsertThenListRoundTripsTheSpec(t *testing.T) {
	r := rig.New(t)
	parent, path, subtext, thread := "repo:/r", "/r/wt", "sub", rig.ThreadID
	spec := branchout.Spec{
		Key:    "repo:/r/wt:/r/wt",
		Parent: &parent,
		Path:   &path,
		Style: branchout.Style{
			Icon:      "git-branch",
			Font:      branchout.FontText,
			Label:     "feat",
			Subtext:   &subtext,
			TitleFrom: branchout.TitleFromThread,
		},
		State:     branchout.State{Phase: branchout.PhaseReady, Detail: "ok"},
		ForThread: &thread,
	}
	folders := r.Deps().Folders
	if err := folders.Upsert(rig.SpaceID, spec); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	rig.RequireEqual(t, len(got), 1)
	rig.RequireEqual(t, got[0].Key, spec.Key)
	rig.RequireEqual(t, *got[0].Parent+*got[0].Path+*got[0].Style.Subtext+*got[0].ForThread, parent+path+subtext+thread)
	rig.RequireEqual(t, [3]string{string(got[0].Style.Font), string(got[0].Style.TitleFrom), string(got[0].State.Phase)}, [3]string{"text", "thread", "ready"})
	rig.RequireEqual(t, [3]string{got[0].Style.Icon, got[0].Style.Label, got[0].State.Detail}, [3]string{"git-branch", "feat", "ok"})
}

func TestFolderViewRemoveAndFaults(t *testing.T) {
	r := rig.New(t)
	folders := r.Deps().Folders
	if err := folders.Upsert(rig.SpaceID, branchout.Spec{Key: "k"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if err := folders.Remove(rig.SpaceID, "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := folders.Remove(rig.SpaceID, "k"); err == nil {
		t.Fatal("Remove of a missing folder succeeded")
	}
	r.Host.Faults.Inject(fake.CallFoldersList, fake.NewError(fake.KindFailed, "boom"), 1)
	if _, err := folders.List(rig.SpaceID); err == nil {
		t.Fatal("List ignored a host failure")
	}
	r.Host.Faults.Inject(fake.CallFoldersUpsert, fake.NewError(fake.KindFailed, "boom"), 1)
	if err := folders.Upsert(rig.SpaceID, branchout.Spec{Key: "k"}); err == nil {
		t.Fatal("Upsert ignored a host failure")
	}
}
