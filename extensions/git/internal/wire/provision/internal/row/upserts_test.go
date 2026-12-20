package row_test

import (
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestUpsertsCreateThenReviseWithTheStoredRevision(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folders := hostFolders{host: host}
	deps := wire.NewDeps(wire.Ports{Listing: folders, Upserts: folders})
	spec := spec.Spec{Key: "repo:/work/app/wt:/work/wt", State: spec.State{Phase: spec.PhaseBusy}}
	for _, phase := range []spec.Phase{spec.PhaseBusy, spec.PhaseReady, spec.PhaseFailed} {
		spec.State.Phase = phase
		if err := deps.Upserts.Upsert(spaceID, spec); err != nil {
			t.Fatalf("upsert %s: %v", phase, err)
		}
	}
	stored, found := host.Folders.Find(spaceID, spec.Key)
	if !found {
		t.Fatal("folder not stored")
	}
	if got, want := []any{stored.Rev, stored.Spec.State.Phase}, []any{uint64(3), "failed"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("stored = %v, want %v", got, want)
	}
}

func TestUpsertsReturnListingFailures(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	folders := hostFolders{host: host}
	deps := wire.NewDeps(wire.Ports{Listing: folders, Upserts: folders})
	if err := deps.Upserts.Upsert(spaceID, spec.Spec{Key: "k"}); err == nil {
		t.Fatal("want an error")
	}
}
