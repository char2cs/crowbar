package hunk_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

const patch = "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,4 +1,4 @@\n a\n-b\n+c\n d\n"

type windowOfCase struct {
	name      string
	text      string
	maxLines  int
	wantText  string
	wantLines int
	truncated bool
}

func (tc windowOfCase) run(t *testing.T) {
	got := hunk.WindowOf(tc.text, tc.maxLines)
	failed := got.Text != tc.wantText || got.Lines != tc.wantLines || got.Truncated != tc.truncated
	if failed {
		t.Fatalf("WindowOf = %+v", got)
	}
}

func TestWindowOf(t *testing.T) {
	tests := []windowOfCase{
		{name: "unlimited", text: patch, maxLines: 0, wantText: patch, wantLines: 8},
		{name: "fits", text: patch, maxLines: 8, wantText: patch, wantLines: 8},
		{name: "empty", text: "", maxLines: 5, wantText: "", wantLines: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestWindowOfCutsAHunkAfterItsLastWholeChange(t *testing.T) {
	got := hunk.WindowOf(patch, 7)
	want := "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n"
	failed := !got.Truncated || got.Text != want || got.Lines != 7
	if failed {
		t.Fatalf("WindowOf = %+v, want text %q", got, want)
	}
	if strings.Count(got.Text, "\n") != got.Lines {
		t.Fatalf("Lines = %d", got.Lines)
	}
}

type uncopiedCase struct {
	limit int
}

func (tc uncopiedCase) run(t *testing.T) {
	t.Helper()
	text := "@@ -0,0 +1,3000 @@\n" + strings.Repeat("+row\n", 3000)
	var got hunk.Patch
	allocs := testing.AllocsPerRun(1, func() { got = hunk.WindowOf(text, tc.limit) })
	if allocs != 0 {
		t.Fatalf("limit %d allocated %v times", tc.limit, allocs)
	}
	if want := (hunk.Patch{Text: text, Lines: 3001}); got != want {
		t.Fatalf("limit %d: lines %d truncated %v", tc.limit, got.Lines, got.Truncated)
	}
}

func TestWindowOfAPatchWithinTheLimitCopiesNothing(t *testing.T) {
	for _, limit := range []int{0, 5000} {
		uncopiedCase{limit: limit}.run(t)
	}
}
