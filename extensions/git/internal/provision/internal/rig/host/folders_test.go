package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

func TestFoldersPinTheAllocatedPathPerHint(t *testing.T) {
	folders := &host.Folders{Host: fake.NewHost(t.TempDir()), Pinned: map[string]string{}}
	first, err := folders.AllocatePath("space-1", "feat")
	if err != nil {
		t.Fatal(err)
	}
	again, err := folders.AllocatePath("space-1", "feat")
	if err != nil || again != first {
		t.Fatalf("second allocation = %q, want %q (err %v)", again, first, err)
	}
}

type upsertCase struct {
	name  string
	specs []spec.Spec
}

func (tc upsertCase) run(t *testing.T) {
	folders := &host.Folders{Host: fake.NewHost(t.TempDir()), Pinned: map[string]string{}}
	for _, item := range tc.specs {
		if err := folders.Upsert("space-1", item); err != nil {
			t.Fatal(err)
		}
	}
	listed, err := folders.List("space-1")
	if err != nil || len(listed) != len(tc.specs) {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}
}

func TestFoldersUpsertThenListRoundTrips(t *testing.T) {
	cases := []upsertCase{
		{name: "none"},
		{name: "one", specs: []spec.Spec{{Key: "repo:/r", State: spec.State{Phase: spec.PhaseReady}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
