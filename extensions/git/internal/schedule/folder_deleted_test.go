package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestFolderDeletedCleansOnlyGitsOwnStorageAndDecorations(t *testing.T) {
	w := newWorld()
	w.storage.keys = []string{"locks/wt-a", "locks/wt-b", "review/wt-a/t1", "review/wt-a/viewed", "review/wt-b/t2", "review/wt-ab/t3"}
	w.marked.paths = []string{"/wt/a/x.go"}
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	wantDeleted := []string{"review/wt-a/t1", "review/wt-a/viewed", "locks/wt-a"}
	if !slices.Equal(w.storage.deleted, wantDeleted) {
		t.Fatalf("deleted = %v, want %v", w.storage.deleted, wantDeleted)
	}
	wantCleared := []schedule.Target{
		{Kind: schedule.TargetFolder, ID: "id-a", Path: "#row.subtitle"},
		{Kind: schedule.TargetFolder, ID: "id-a", Path: "#row.badges"},
		{Kind: schedule.TargetFile, ID: space, Path: "/wt/a/x.go#row.badges"},
	}
	if !slices.Equal(w.decorations.cleared, wantCleared) {
		t.Fatalf("cleared = %v, want %v", w.decorations.cleared, wantCleared)
	}
	if recorded, found := w.marked.recorded["id-a"]; !found || len(recorded) != 0 {
		t.Fatalf("recorded = %v", w.marked.recorded)
	}
}

func TestFolderDeletedLeavesTheMarksAloneWhenNothingWasBadged(t *testing.T) {
	w := newWorld()
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if len(w.marked.recorded) != 0 {
		t.Fatalf("recorded = %v", w.marked.recorded)
	}
}

type deletedFailureCase struct {
	name  string
	setup func(*world)
}

func (tc deletedFailureCase) run(t *testing.T) {
	w := newWorld()
	w.marked.paths = []string{"/wt/a/x.go"}
	tc.setup(w)
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func TestFolderDeletedReportsFailures(t *testing.T) {
	cases := []deletedFailureCase{
		{name: "storage", setup: func(w *world) { w.storage.err = errFault }},
		{name: "decorations", setup: func(w *world) { w.decorations.err = errFault }},
		{name: "marked", setup: func(w *world) { w.marked.err = errFault }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
