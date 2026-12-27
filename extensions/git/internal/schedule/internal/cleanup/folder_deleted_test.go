package cleanup_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/cleanup"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestFolderDeletedCleansOnlyGitsOwnStorageAndDecorations(t *testing.T) {
	w := planner.New()
	w.Stored = []string{"locks/wt-a", "review/wt-a/t1", "review/wt-a/viewed", "review/wt-b/t2", "review/wt-ab/t3"}
	w.Badges = []string{"/wt/a/x.go"}
	if err := cleanup.New(w.Deps()).FolderDeleted(planner.Space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	want := []string{
		"delete review/wt-a/t1",
		"delete review/wt-a/viewed",
		"delete locks/wt-a",
		"delete pulls/wt-a",
		"delete seen/wt-a",
		"clear folder id-a row.subtitle",
		"clear folder id-a row.badges",
		"clear file space-1/wt/a/x.go row.badges",
		"badge id-a",
	}
	if !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

func TestFolderDeletedLeavesTheMarksAloneWhenNothingWasBadged(t *testing.T) {
	w := planner.New()
	if err := cleanup.New(w.Deps()).FolderDeleted(planner.Space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if slices.Contains(w.Did, "badge id-a") {
		t.Fatalf("did = %v", w.Did)
	}
}

func TestFolderDeletedReportsFailures(t *testing.T) {
	for _, name := range []string{"list", "delete", "clear", "badged", "badge"} {
		w := planner.New()
		w.Badges = []string{"/wt/a/x.go"}
		w.Failures[name] = planner.ErrFault
		if err := cleanup.New(w.Deps()).FolderDeleted(planner.Space, "id-a", "wt-a"); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}
