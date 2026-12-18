package rig

import (
	"testing"
)

func TestHostFoldersListsAndMovesFolders(t *testing.T) {
	r := New(t)
	r.Seed("user:1", "", "/u1", "one")
	folders := hostFolders{host: r.Host}
	if err := folders.Move(SpaceID, "user:1", r.RepoKey()); err != nil {
		t.Fatalf("Move: %v", err)
	}
	listed, err := folders.List(SpaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, entry := range listed {
		if entry.Spec.Key == "user:1" {
			RequireEqual(t, *entry.Spec.Parent, r.RepoKey())
			RequireEqual(t, entry.Spec.Style.Label, "one")
			return
		}
	}
	t.Fatal("moved folder not listed")
}

func TestHostFoldersMoveReportsAMissingFolder(t *testing.T) {
	r := New(t)
	if err := (hostFolders{host: r.Host}).Move(SpaceID, "none", ""); err == nil {
		t.Fatal("Move of a missing folder succeeded")
	}
}
