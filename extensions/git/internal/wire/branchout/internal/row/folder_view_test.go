package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

func requireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFolderViewUpsertThenListRoundTripsTheSpec(t *testing.T) {
	parent, path, subtext, thread := "repo:/r", "/r/wt", "sub", "thread-1"
	item := record.Spec{
		Key:    "repo:/r/wt:/r/wt",
		Parent: &parent,
		Path:   &path,
		Style: record.Style{
			Icon:      "git-branch",
			Font:      record.FontText,
			Label:     "feat",
			Subtext:   &subtext,
			TitleFrom: record.TitleFromThread,
		},
		State:     record.State{Phase: record.PhaseReady, Detail: "ok"},
		ForThread: &thread,
	}
	folders := row.New(hostFolders{host: fake.NewHost(t.TempDir())})
	if err := folders.Upsert("space-1", item); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, err := folders.List("space-1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	requireEqual(t, len(got), 1)
	requireEqual(t, got[0].Key, item.Key)
	requireEqual(t, *got[0].Parent+*got[0].Path+*got[0].Style.Subtext+*got[0].ForThread, parent+path+subtext+thread)
	requireEqual(t, [3]string{string(got[0].Style.Font), string(got[0].Style.TitleFrom), string(got[0].State.Phase)}, [3]string{"text", "thread", "ready"})
	requireEqual(t, [3]string{got[0].Style.Icon, got[0].Style.Label, got[0].State.Detail}, [3]string{"git-branch", "feat", "ok"})
}

func TestFolderViewRemoveAndFaults(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folders := row.New(hostFolders{host: host})
	if err := folders.Upsert("space-1", record.Spec{Key: "k"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if err := folders.Remove("space-1", "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := folders.Remove("space-1", "k"); err == nil {
		t.Fatal("Remove of a missing folder succeeded")
	}
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := folders.List("space-1"); err == nil {
		t.Fatal("List ignored a host failure")
	}
	host.Faults.Inject(fault.CallFoldersUpsert, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := folders.Upsert("space-1", record.Spec{Key: "k"}); err == nil {
		t.Fatal("Upsert ignored a host failure")
	}
}

type hostFolders struct {
	host *fake.Host
}

func (h hostFolders) List(space string) (
	folders []spec.Folder,
	err error,
) {
	listed, err := h.host.Folders.List(space)
	for _, entry := range listed {
		folders = append(folders, hostFolderOf(entry))
	}
	return folders, err
}

func (h hostFolders) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	stored spec.Folder,
	err error,
) {
	upserted, err := h.host.Folders.Upsert(fakeSpecOf(item), expectedRev)
	return hostFolderOf(upserted), err
}

func (h hostFolders) Relabel(
	space string,
	key string,
	label string,
) error {
	_, _, reviser := hostfolder.New(folder.Table(h.host.Folders), unobserved{})
	return reviser.Relabel(space, key, label)
}

type unobserved struct{}

func (unobserved) Written(spec.Folder) {}

func (h hostFolders) Remove(
	space string,
	key string,
) error {
	return h.host.Folders.Remove(space, key)
}

func hostFolderOf(entry folder.Folder) spec.Folder {
	item := entry.Spec
	return spec.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: spec.Spec{
			SpaceID: item.SpaceID,
			Key:     item.Key,
			Parent:  item.Parent,
			Path:    item.Path,
			Style: style.Style{
				Icon:      item.Style.Icon,
				Font:      style.Font(item.Style.Font),
				Label:     item.Style.Label,
				Subtext:   item.Style.Subtext,
				TitleFrom: style.TitleFrom(item.Style.TitleFrom),
				View:      item.Style.View,
			},
			State:     spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
			ForThread: item.ForThread,
		},
	}
}

func fakeSpecOf(item spec.Spec) folder.Spec {
	return folder.Spec{
		SpaceID: item.SpaceID,
		Key:     item.Key,
		Parent:  item.Parent,
		Path:    item.Path,
		Style: folder.Style{
			Icon:      item.Style.Icon,
			Font:      string(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: string(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     folder.State{Phase: string(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}
