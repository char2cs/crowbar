package hunk_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

const patch = "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,4 +1,4 @@\n a\n-b\n+c\n d\n"

func TestWindowOf(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		maxLines  int
		wantText  string
		wantLines int
		truncated bool
	}{
		{name: "unlimited", text: patch, maxLines: 0, wantText: patch, wantLines: 8},
		{name: "fits", text: patch, maxLines: 8, wantText: patch, wantLines: 8},
		{name: "empty", text: "", maxLines: 5, wantText: "", wantLines: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := hunk.WindowOf(tc.text, tc.maxLines)
			if got.Text != tc.wantText || got.Lines != tc.wantLines || got.Truncated != tc.truncated {
				t.Fatalf("WindowOf = %+v", got)
			}
		})
	}
}

func TestWindowOfCutsAHunkAfterItsLastWholeChange(t *testing.T) {
	got := hunk.WindowOf(patch, 7)
	want := "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n"
	if !got.Truncated || got.Text != want || got.Lines != 7 {
		t.Fatalf("WindowOf = %+v, want text %q", got, want)
	}
	if strings.Count(got.Text, "\n") != got.Lines {
		t.Fatalf("Lines = %d", got.Lines)
	}
}
