package row_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestListingReturnsTheSpecsOfTheSpace(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	label := "feat"
	path := "/work/wt"
	spec := fake.FolderSpec{
		SpaceID:   spaceID,
		Key:       "repo:/work/app/wt:/work/wt",
		Path:      &path,
		Style:     fake.Style{Font: "text", Label: label, TitleFrom: "thread"},
		State:     fake.FolderState{Phase: "busy", Detail: "Creating"},
		ForThread: &label,
	}
	if _, err := host.Folders.Upsert(spec, nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	deps := wire.NewDeps(wire.Ports{Listing: hostFolders{host: host}})
	specs, err := deps.Listing.List(spaceID)
	if err != nil || len(specs) != 1 {
		t.Fatalf("specs = %+v err %v", specs, err)
	}
	want := provision.Spec{
		Key:       spec.Key,
		Path:      &path,
		Style:     provision.Style{Font: "text", Label: label, TitleFrom: "thread"},
		State:     provision.State{Phase: provision.PhaseBusy, Detail: "Creating"},
		ForThread: &label,
	}
	if !reflect.DeepEqual(specs[0], want) {
		t.Fatalf("spec = %+v, want %+v", specs[0], want)
	}
}

func TestListingFailureIsReturned(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fake.CallFoldersList, fake.NewError(fake.KindUnavailable, "down"), 1)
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
	stored []folder.Stored,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, entry := range listed {
		stored = append(stored, folder.Stored{ID: entry.ID, Rev: entry.Rev, Spec: folderSpec(entry.Spec)})
	}
	return stored, err
}

func (f hostFolders) Upsert(
	space string,
	spec folder.Spec,
	rev uint64,
) (
	stored folder.Stored,
	err error,
) {
	upserted, err := f.host.Folders.Upsert(fakeSpec(space, spec), &rev)
	if err != nil {
		return folder.Stored{}, err
	}
	return folder.Stored{ID: upserted.ID, Rev: upserted.Rev, Spec: spec}, nil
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

func folderSpec(spec fake.FolderSpec) folder.Spec {
	return folder.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: folder.Style{
			Icon:      spec.Style.Icon,
			Font:      folder.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: folder.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     folder.State{Phase: folder.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fakeSpec(
	space string,
	spec folder.Spec,
) fake.FolderSpec {
	return fake.FolderSpec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: fake.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     fake.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
