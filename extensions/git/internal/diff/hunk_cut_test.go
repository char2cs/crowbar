package diff_test

import (
	"strings"
	"testing"
)

type hunkCutCase struct {
	name     string
	hunk     string
	maxLines int
	want     string
}

func (tc hunkCutCase) run(t *testing.T) {
	got := windowOf(t, tc.hunk, tc.maxLines)
	if got.Text != tc.want {
		t.Fatalf("text = %q, want %q", got.Text, tc.want)
	}
	if !got.Truncated {
		t.Fatal("patch is not truncated")
	}
	if got.Lines != strings.Count(tc.want, "\n") {
		t.Fatalf("lines = %d, want %d", got.Lines, strings.Count(tc.want, "\n"))
	}
}

func TestPatchWindowCutsAHunkAtTheLimit(t *testing.T) {
	cases := []hunkCutCase{
		{
			name:     "counts context additions and removals of the kept lines",
			hunk:     "@@ -5,4 +5,4 @@ ctx\n a\n-b\n+B\n c\n",
			maxLines: 4,
			want:     "@@ -5,2 +5,2 @@ ctx\n a\n-b\n+B\n",
		},
		{
			name:     "no newline marker weighs nothing",
			hunk:     "@@ -1,2 +1,2 @@\n-a\n\\ No newline at end of file\n+b\n c\n",
			maxLines: 4,
			want:     "@@ -1,1 +1,1 @@\n-a\n\\ No newline at end of file\n+b\n",
		},
		{
			name:     "kept lines without a change drop the hunk",
			hunk:     "@@ -1,3 +1,3 @@\n a\n b\n-c\n+d\n",
			maxLines: 3,
			want:     "",
		},
		{
			name:     "room for the header only drops the hunk",
			hunk:     "@@ -1,2 +1,2 @@\n-a\n+b\n",
			maxLines: 1,
			want:     "",
		},
		{
			name:     "malformed header drops the hunk",
			hunk:     "@@ nonsense\n-a\n+b\n c\n",
			maxLines: 3,
			want:     "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
