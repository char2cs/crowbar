package cleanup_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
)

func TestNewCleanerDropsStorageThroughItsDeps(t *testing.T) {
	w := newWorld()
	w.storage.keys = []string{"locks/wt-a"}
	if err := cleanup.New(w.deps()).FolderDeleted(space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if len(w.storage.deleted) != 1 || w.storage.deleted[0] != "locks/wt-a" {
		t.Fatalf("deleted = %v", w.storage.deleted)
	}
}
