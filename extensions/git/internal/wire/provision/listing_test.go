package provision_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestListingReturnsTheSpecsOfTheSpace(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	label := "feat"
	path := "/work/wt"
	spec := folder.FolderSpec{
		SpaceID:   spaceID,
		Key:       "repo:/work/app/wt:/work/wt",
		Path:      &path,
		Style:     folder.Style{Font: "text", Label: label, TitleFrom: "thread"},
		State:     folder.FolderState{Phase: "busy", Detail: "Creating"},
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
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	deps := wire.NewDeps(wire.Ports{Listing: hostFolders{host: host}})
	if _, err := deps.Listing.List(spaceID); err == nil {
		t.Fatal("want an error")
	}
}
