package payload_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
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

// The app stops an extension call after 2s of CPU, and a large branch is
// answered in one call. It only bites under wasm, where collection is costly.
func TestALargeBranchIsAnsweredInsideTheCallBudget(t *testing.T) {
	const files = 25000
	var names, counts strings.Builder
	for i := range files {
		path := "app/desktop/crates/some/module/file" + strconv.Itoa(i) + ".rs"
		names.WriteString("A\x00" + path + "\x00")
		counts.WriteString(strconv.Itoa(i) + "\t0\t" + path + "\x00")
	}
	listed, counted := names.String(), counts.String()
	started := time.Now()

	summaries := tree.ParseNameStatus(listed)
	totals := tree.ParseNumstat(counted)
	answered, err := codec.EncodeJSON(payload.Payload{Files: payload.ChangedFiles(summaries)})

	if err != nil || len(answered) == 0 || len(totals) != files {
		t.Fatalf("answer: %d counts, %v", len(totals), err)
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("%d files took %v", files, took)
	}
}
