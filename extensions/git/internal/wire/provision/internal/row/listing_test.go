package row_test

import (
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/provision/style"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestListingReturnsTheSpecsOfTheSpace(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	label := "feat"
	path := "/work/wt"
	item := domainfolder.Spec{
		SpaceID:   spaceID,
		Key:       "repo:/work/app/wt:/work/wt",
		Path:      &path,
		Style:     domainfolder.Style{Font: "text", Label: label, TitleFrom: "thread"},
		State:     domainfolder.State{Phase: "busy", Detail: "Creating"},
		ForThread: &label,
	}
	if _, err := host.Folders.Upsert(item, nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	deps := wire.NewDeps(wire.Ports{Listing: hostFolders{host: host}})
	specs, err := deps.Listing.List(spaceID)
	if err != nil || len(specs) != 1 {
		t.Fatalf("specs = %+v err %v", specs, err)
	}
	want := spec.Spec{
		Key:       item.Key,
		Path:      &path,
		Style:     style.Style{Font: "text", Label: label, TitleFrom: "thread"},
		State:     spec.State{Phase: spec.PhaseBusy, Detail: "Creating"},
		ForThread: &label,
	}
	if !reflect.DeepEqual(specs[0], want) {
		t.Fatalf("item = %+v, want %+v", specs[0], want)
	}
}

func TestListingFailureIsReturned(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	deps := wire.NewDeps(wire.Ports{Listing: hostFolders{host: host}})
	if _, err := deps.Listing.List(spaceID); err == nil {
		t.Fatal("want an error")
	}
}

const spaceID = "space-1"

type hostFolders struct {
	host *fake.Host
}

func (f hostFolders) List(space string) (
	stored []store.Entry,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, entry := range listed {
		stored = append(stored, store.Entry{ID: entry.ID, Rev: entry.Rev, Spec: folderSpec(entry.Spec)})
	}
	return stored, err
}

func (f hostFolders) Upsert(
	space string,
	item record.Spec,
	rev uint64,
) (
	stored store.Entry,
	err error,
) {
	upserted, err := f.host.Folders.Upsert(fakeSpec(space, item), &rev)
	if err != nil {
		return store.Entry{}, err
	}
	return store.Entry{ID: upserted.ID, Rev: upserted.Rev, Spec: item}, nil
}

func (f hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return f.host.Folders.AllocatePath(space, hint)
}

func folderSpec(item domainfolder.Spec) record.Spec {
	return record.Spec{
		Key:    item.Key,
		Parent: item.Parent,
		Path:   item.Path,
		Style: record.Style{
			Icon:      item.Style.Icon,
			Font:      record.Font(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: record.TitleFrom(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     record.State{Phase: record.Phase(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}

func fakeSpec(
	space string,
	item record.Spec,
) domainfolder.Spec {
	return domainfolder.Spec{
		SpaceID: space,
		Key:     item.Key,
		Parent:  item.Parent,
		Path:    item.Path,
		Style: domainfolder.Style{
			Icon:      item.Style.Icon,
			Font:      string(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: string(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     domainfolder.State{Phase: string(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}
