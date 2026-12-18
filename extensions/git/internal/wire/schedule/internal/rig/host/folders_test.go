package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig/host"
)

func TestHostFoldersListsAndMovesFolders(t *testing.T) {
	r := rig.New(t)
	r.Seed("user:1", "", "/u1", "one")
	folders := host.Folders{Host: r.Host}
	if err := folders.Move(rig.SpaceID, "user:1", r.RepoKey()); err != nil {
		t.Fatalf("Move: %v", err)
	}
	listed, err := folders.List(rig.SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range listed {
		if entry.Spec.Key == "user:1" {
			rig.RequireEqual(t, *entry.Spec.Parent, r.RepoKey())
			rig.RequireEqual(t, entry.Spec.Style.Label, "one")
			return
		}
	}
	t.Fatal("moved folder not listed")
}

func TestHostFoldersMoveReportsAMissingFolder(t *testing.T) {
	r := rig.New(t)
	if err := (host.Folders{Host: r.Host}).Move(rig.SpaceID, "none", ""); err == nil {
		t.Fatal("Move of a missing folder succeeded")
	}
}
