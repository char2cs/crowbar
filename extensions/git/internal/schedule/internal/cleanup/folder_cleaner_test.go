package cleanup_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestNewCleanerDropsStorageThroughItsDeps(t *testing.T) {
	w := planner.New()
	if err := cleanup.New(w.Deps()).FolderDeleted(planner.Space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if !slices.Contains(w.Did, "delete locks/wt-a") {
		t.Fatalf("did = %v", w.Did)
	}
}
