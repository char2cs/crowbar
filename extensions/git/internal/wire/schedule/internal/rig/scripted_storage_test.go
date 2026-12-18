package rig

import (
	"slices"
	"testing"
)

func TestScriptedStorageListsNothingAndRecordsDeletes(t *testing.T) {
	storage := &scriptedStorage{}
	keys, err := storage.List("p")
	if err != nil || len(keys) != 0 {
		t.Fatalf("List = %v, %v", keys, err)
	}
	if err = storage.Delete("k"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !slices.Equal(storage.deleted, []string{"k"}) {
		t.Fatalf("deleted = %v", storage.deleted)
	}
}
