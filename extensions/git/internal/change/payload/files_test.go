package payload_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

func TestChangedFilesMapsStatusCountsAndSignature(t *testing.T) {
	got := payload.ChangedFiles([]summary.Summary{
		{Path: "a", Status: summary.StatusUntracked, Additions: 3},
		{Path: "b", OldPath: "old", Status: summary.StatusRenamed, Additions: -1, Deletions: 2},
		{Path: "c", Status: summary.StatusDeleted, Deletions: 1},
		{Path: "d", Status: summary.StatusModified},
	})
	want := []payload.File{
		{Path: "a", Status: "added", Added: 3, Signature: "A||3|0"},
		{Path: "b", Status: string(summary.StatusRenamed), Deleted: 2, Signature: "R|old|-1|2"},
		{Path: "c", Status: string(summary.StatusDeleted), Deleted: 1, Signature: "D||0|1"},
		{Path: "d", Status: string(summary.StatusModified), Signature: "M||0|0"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ChangedFiles = %+v, want %+v", got, want)
	}
}

func TestUncommittedPaths(t *testing.T) {
	got := payload.UncommittedPaths([]summary.Summary{{Path: "a", Uncommitted: true}, {Path: "b"}})
	if !slices.Equal(got, []string{"a"}) {
		t.Fatalf("UncommittedPaths = %v", got)
	}
	if empty := payload.UncommittedPaths(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("UncommittedPaths(nil) = %v", empty)
	}
}
