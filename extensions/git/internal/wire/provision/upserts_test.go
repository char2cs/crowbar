package provision_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

func TestUpsertsCreateThenReviseWithTheStoredRevision(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folders := hostFolders{host: host}
	deps := wire.NewDeps(wire.Ports{Listing: folders, Upserts: folders})
	specValue := provision.Spec{Key: "repo:/work/app/wt:/work/wt", State: provision.State{Phase: provision.PhaseBusy}}
	for _, phase := range []provision.Phase{provision.PhaseBusy, provision.PhaseReady, provision.PhaseFailed} {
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
	if err := deps.Upserts.Upsert(spaceID, provision.Spec{Key: "k"}); err == nil {
		t.Fatal("want an error")
	}
}
