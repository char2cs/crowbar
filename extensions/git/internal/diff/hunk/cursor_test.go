package hunk_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
)

type cursorCase struct {
	name   string
	header string
	lines  []string
	rest   string
	taken  string
}

func (tc cursorCase) run(t *testing.T) {
	rest, taken, entered := hunk.HeaderAfter(tc.header, tc.lines...)
	if !entered {
		t.Fatalf("did not enter %q", tc.header)
	}
	if rest != tc.rest || taken != tc.taken {
		t.Fatalf("rest = %q, taken = %q", rest, taken)
	}
}

func TestCursorSplitsAHunkIntoWhatIsTakenAndWhatRemains(t *testing.T) {
	cases := []cursorCase{
		{name: "nothing taken", header: "@@ -5,3 +7,4 @@ f()", rest: "@@ -5,3 +7,4 @@\n", taken: "@@ -5,0 +7,0 @@ f()\n"},
		{name: "each kind of line", header: "@@ -5,3 +7,4 @@", lines: []string{" a", "-b", "+c", "\\ No newline at end of file", "+d"}, rest: "@@ -7,1 +10,1 @@\n", taken: "@@ -5,2 +7,3 @@\n"},
		{name: "an empty line is context", header: "@@ -1,2 +1,2 @@", lines: []string{""}, rest: "@@ -2,1 +2,1 @@\n", taken: "@@ -1,1 +1,1 @@\n"},
		{name: "a new file has no old side", header: "@@ -0,0 +1,3 @@", lines: []string{"+a"}, rest: "@@ -0,0 +2,2 @@\n", taken: "@@ -0,0 +1,1 @@\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCursorEntersOnlyAHunkHeader(t *testing.T) {
	for _, line := range []string{"diff --git a/f b/f", "@@ nonsense", ""} {
		if _, _, entered := hunk.HeaderAfter(line); entered {
			t.Fatalf("entered %q", line)
		}
	}
}
