package rig

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

func TestHostFoldersUpsertsListsAndRemoves(t *testing.T) {
	folders := hostFolders{host: fake.NewHost(t.TempDir())}
	path, err := folders.AllocatePath(SpaceID, "hint")
	if err != nil || path == "" {
		t.Fatalf("AllocatePath = %q, %v", path, err)
	}
	spec := hostfolder.Spec{SpaceID: SpaceID, Key: "k", Path: &path, Style: hostfolder.Style{Label: "l"}}
	if _, err = folders.Upsert(spec, nil); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	listed, err := folders.List(SpaceID)
	if err != nil || len(listed) != 1 {
		t.Fatalf("List = %v, %v", listed, err)
	}
	RequireEqual(t, listed[0].Spec.Style.Label, "l")
	if err = folders.Remove(SpaceID, "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if listed, _ = folders.List(SpaceID); len(listed) != 0 {
		t.Fatalf("after Remove = %v", listed)
	}
}
