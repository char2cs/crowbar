package hunk_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

type windowOfDropsAHunkWithNoRoomOrNoChangeCase struct {
	name     string
	text     string
	maxLines int
	want     string
}

func (tc windowOfDropsAHunkWithNoRoomOrNoChangeCase) run(t *testing.T) {
	got := hunk.WindowOf(tc.text, tc.maxLines)
	if got.Text != tc.want || !got.Truncated {
		t.Fatalf("WindowOf = %+v, want text %q", got, tc.want)
	}
}

func TestWindowOfDropsAHunkWithNoRoomOrNoChange(t *testing.T) {
	tests := []windowOfDropsAHunkWithNoRoomOrNoChangeCase{
		{name: "no room for the header and a line", text: "diff --git a/f b/f\n@@ -1,3 +1,3 @@\n-a\n+b\n c\n", maxLines: 2, want: "diff --git a/f b/f\n"},
		{name: "only context fits", text: "diff --git a/f b/f\n--- a/f\n@@ -1,4 +1,4 @@\n a\n b\n-c\n+d\n", maxLines: 4, want: "diff --git a/f b/f\n--- a/f\n"},
		{name: "an added line counts only on the new side", text: "diff --git a/f b/f\n@@ -1,2 +1,3 @@\n+a\n b\n c\n", maxLines: 3, want: "diff --git a/f b/f\n@@ -1,0 +1,1 @@\n+a\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
