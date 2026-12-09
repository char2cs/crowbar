package diff_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

type hunkHeaderCase struct {
	name   string
	header string
	want   []diff.HunkShape
}

func (tc hunkHeaderCase) run(t *testing.T) {
	files := outlineOf(t, "diff --git a/a.txt b/a.txt\n"+tc.header+"\n")
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if !slices.Equal(files[0].Hunks, tc.want) {
		t.Fatalf("hunks = %+v, want %+v", files[0].Hunks, tc.want)
	}
}

func TestOutlineParsesHunkHeaders(t *testing.T) {
	cases := []hunkHeaderCase{
		{
			name:   "both counts",
			header: "@@ -3,2 +4,5 @@",
			want:   []diff.HunkShape{{OldStart: 3, OldLines: 2, NewStart: 4, NewLines: 5}},
		},
		{
			name:   "implicit counts",
			header: "@@ -3 +4 @@ func main() {",
			want:   []diff.HunkShape{{OldStart: 3, OldLines: 1, NewStart: 4, NewLines: 1}},
		},
		{
			name:   "empty old side",
			header: "@@ -0,0 +1,3 @@",
			want:   []diff.HunkShape{{NewStart: 1, NewLines: 3}},
		},
		{name: "missing terminator", header: "@@ -1 +1", want: []diff.HunkShape{}},
		{name: "too many ranges", header: "@@ -1 +1 +2 @@", want: []diff.HunkShape{}},
		{name: "swapped signs", header: "@@ +1 -1 @@", want: []diff.HunkShape{}},
		{name: "non numeric start", header: "@@ -a +1 @@", want: []diff.HunkShape{}},
		{name: "non numeric count", header: "@@ -1,x +1 @@", want: []diff.HunkShape{}},
		{name: "non numeric new count", header: "@@ -1 +1,x @@", want: []diff.HunkShape{}},
		{name: "bare sign", header: "@@ - +1 @@", want: []diff.HunkShape{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
