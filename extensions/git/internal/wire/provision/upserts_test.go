package provision_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestUpsertsCreateThenReviseWithTheStoredRevision(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folders := hostFolders{host: host}
	deps := wire.NewDeps(wire.Ports{Listing: folders, Upserts: folders})
	specValue := spec.Spec{Key: "repo:/work/app/wt:/work/wt", State: spec.State{Phase: spec.PhaseBusy}}
	for _, phase := range []spec.Phase{spec.PhaseBusy, spec.PhaseReady, spec.PhaseFailed} {
		specValue.State.Phase = phase
		if err := deps.Upserts.Upsert(spaceID, specValue); err != nil {
			t.Fatalf("upsert %s: %v", phase, err)
		}
	}
	stored, found := host.Folders.Find(spaceID, specValue.Key)
	if !found {
		t.Fatal("folder not stored")
	}
	if got, want := []any{stored.Rev, stored.Spec.State.Phase}, []any{uint64(3), "failed"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("stored = %v, want %v", got, want)
	}
}

func TestUpsertsReturnListingFailures(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fake.CallFoldersList, fake.NewError(fake.KindUnavailable, "down"), 1)
	folders := hostFolders{host: host}
	deps := wire.NewDeps(wire.Ports{Listing: folders, Upserts: folders})
	if err := deps.Upserts.Upsert(spaceID, spec.Spec{Key: "k"}); err == nil {
		t.Fatal("want an error")
	}
}
