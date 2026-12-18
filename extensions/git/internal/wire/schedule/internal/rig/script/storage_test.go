package script

import (
	"slices"
	"testing"
)

func TestScriptedStorageListsNothingAndRecordsDeletes(t *testing.T) {
	storage := &Storage{}
	keys, err := storage.List("p")
	if err != nil || len(keys) != 0 {
		t.Fatalf("List = %v, %v", keys, err)
	}
	if err = storage.Delete("k"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !slices.Equal(storage.Deleted, []string{"k"}) {
		t.Fatalf("Deleted = %v", storage.Deleted)
	}
}
