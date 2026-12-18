package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestFolderViewUpsertThenListRoundTripsTheSpec(t *testing.T) {
	r := newRig(t)
	parent, path, subtext, thread := "repo:/r", "/r/wt", "sub", threadID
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
	folders := r.deps().Folders
	if err := folders.Upsert(spaceID, spec); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	requireEqual(t, len(got), 1)
	requireEqual(t, got[0].Key, spec.Key)
	requireEqual(t, *got[0].Parent+*got[0].Path+*got[0].Style.Subtext+*got[0].ForThread, parent+path+subtext+thread)
	requireEqual(t, [3]string{string(got[0].Style.Font), string(got[0].Style.TitleFrom), string(got[0].State.Phase)}, [3]string{"text", "thread", "ready"})
	requireEqual(t, [3]string{got[0].Style.Icon, got[0].Style.Label, got[0].State.Detail}, [3]string{"git-branch", "feat", "ok"})
}

func TestFolderViewRemoveAndFaults(t *testing.T) {
	r := newRig(t)
	folders := r.deps().Folders
	if err := folders.Upsert(spaceID, branchout.Spec{Key: "k"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if err := folders.Remove(spaceID, "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := folders.Remove(spaceID, "k"); err == nil {
		t.Fatal("Remove of a missing folder succeeded")
	}
	r.host.Faults.Inject(fake.CallFoldersList, fake.NewError(fake.KindFailed, "boom"), 1)
	if _, err := folders.List(spaceID); err == nil {
		t.Fatal("List ignored a host failure")
	}
	r.host.Faults.Inject(fake.CallFoldersUpsert, fake.NewError(fake.KindFailed, "boom"), 1)
	if err := folders.Upsert(spaceID, branchout.Spec{Key: "k"}); err == nil {
		t.Fatal("Upsert ignored a host failure")
	}
}

const threadID = "thread-1"
