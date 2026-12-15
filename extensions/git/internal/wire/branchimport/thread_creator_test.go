package branchimport_test

import (
	"slices"
	"testing"
)

func TestThreadsCreateInTheSpaceAndFolder(t *testing.T) {
	r := newRig(t)
	id, err := r.deps.Threads.Create(spaceID, "repo:/work/app")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	info, err := r.host.Threads.Get(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	listed, err := r.host.Threads.List("repo:/work/app")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	ids := []string{}
	for _, listedInfo := range listed {
		ids = append(ids, listedInfo.ID)
	}
	if info.SpaceID != spaceID || !slices.Equal(ids, []string{id}) {
		t.Fatalf("space %q ids %v", info.SpaceID, ids)
	}
}
