package tree_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

func TestStaleEntriesKeepsTouchedUncountedOrUnquotableEntriesRenamesFirst(t *testing.T) {
	entries := []summary.Summary{
		{Path: "clean.go", Status: summary.StatusModified},
		{Path: "dirty.go", Status: summary.StatusModified},
		{Path: "renamed.go", OldPath: "old.go", Status: summary.StatusRenamed},
		{Path: "uncounted.go", Status: summary.StatusModified},
		{Path: "sp ace.go", Status: summary.StatusModified},
	}
	dirty := map[string]struct{}{"dirty.go": {}, "old.go": {}}
	committed := map[string]summary.Count{
		"clean.go": {}, "dirty.go": {}, "renamed.go": {}, "sp ace.go": {},
	}
	got := tree.StaleEntries(entries, dirty, committed)
	var paths []string
	for _, entry := range got {
		paths = append(paths, entry.Path)
	}
	if want := []string{"renamed.go", "dirty.go", "uncounted.go", "sp ace.go"}; !slices.Equal(paths, want) {
		t.Fatalf("StaleEntries = %v, want %v", paths, want)
	}
}

func TestMergeCountsRefreshesOnlyTheStaleEntries(t *testing.T) {
	entries := []summary.Summary{{Path: "a"}, {Path: "b"}, {Path: "c"}}
	committed := map[string]summary.Count{"a": {Additions: 1}, "b": {Additions: 2}, "gone": {Additions: 9}}
	stale := []summary.Summary{{Path: "b"}, {Path: "c"}}
	fresh := map[string]summary.Count{"b": {Additions: 20}}
	got := tree.MergeCounts(entries, committed, stale, fresh)
	want := map[string]summary.Count{"a": {Additions: 1}, "b": {Additions: 20}}
	failed := len(got) != len(want) || got["a"] != want["a"] || got["b"] != want["b"]
	if failed {
		t.Fatalf("MergeCounts = %v, want %v", got, want)
	}
}
