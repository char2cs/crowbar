package excerpt_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
)

const (
	fileHeader = "diff --git a/f b/f\nindex 1..2 100644\n--- a/f\n+++ b/f\n"
	changed    = fileHeader + "@@ -1,5 +1,6 @@ func one\n a\n-b\n+B\n+c\n d\n e\n f\n" +
		"@@ -40,2 +41,3 @@\n x\n+y\n z\n\\ No newline at end of file\n"
)

type excerptCase struct {
	name  string
	text  string
	place excerpt.Place
	want  string
}

func (tc excerptCase) run(t *testing.T) {
	reading := excerpt.New(tc.place)
	_, err := reading.Write([]byte(tc.text))
	if tc.want != "" && !errors.Is(err, output.ErrEnough) {
		t.Fatalf("the reading went on after the lines were found: %v", err)
	}
	if got := reading.Excerpt().Text; got != tc.want {
		t.Fatalf("excerpt = %q, want %q", got, tc.want)
	}
}

func longFile(lines int) string {
	var text strings.Builder
	fmt.Fprintf(&text, "%s@@ -0,0 +1,%d @@\n", fileHeader, lines)
	for number := range lines {
		fmt.Fprintf(&text, "+line %d\n", number+1)
	}
	return text.String()
}

func TestAnExcerptHoldsTheLinesAndALittleBefore(t *testing.T) {
	cases := []excerptCase{
		{
			name: "one line of the new side", text: changed, place: excerpt.Place{Side: "new", Start: 5, Line: 5},
			want: fileHeader + "@@ -3,2 +2,4 @@\n+B\n+c\n d\n e\n",
		},
		{
			name: "one line of the old side", text: changed, place: excerpt.Place{Side: "old", Start: 2, Line: 2},
			want: fileHeader + "@@ -1,2 +1,1 @@\n a\n-b\n",
		},
		{
			name: "a later hunk", text: changed, place: excerpt.Place{Side: "new", Start: 42, Line: 42},
			want: fileHeader + "@@ -40,1 +41,2 @@\n x\n+y\n",
		},
		{
			name: "a last line without its end", text: changed + "after\n", place: excerpt.Place{Side: "new", Start: 43, Line: 43},
			want: fileHeader + "@@ -40,2 +41,3 @@\n x\n+y\n z\n\\ No newline at end of file\n",
		},
		{
			name: "deep inside one long hunk", text: longFile(30_000), place: excerpt.Place{Side: "new", Start: 29_000, Line: 29_001},
			want: fileHeader + "@@ -0,0 +28997,5 @@\n+line 28997\n+line 28998\n+line 28999\n+line 29000\n+line 29001\n",
		},
		{
			name: "more lines than an excerpt shows", text: longFile(50), place: excerpt.Place{Side: "new", Start: 10, Line: 40},
			want: fileHeader + "@@ -0,0 +29,12 @@\n+line 29\n+line 30\n+line 31\n+line 32\n+line 33\n+line 34\n" +
				"+line 35\n+line 36\n+line 37\n+line 38\n+line 39\n+line 40\n",
		},
		{name: "a line that did not change", text: changed, place: excerpt.Place{Side: "new", Start: 20, Line: 20}},
		{name: "nothing changed", place: excerpt.Place{Side: "new", Start: 1, Line: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestTheLinesPassedOnTheWayAreNotCopied(t *testing.T) {
	const passed, mostAllocations = 20000, 200
	text := []byte(longFile(passed))
	place := excerpt.Place{Side: "new", Start: passed, Line: passed}

	allocations := testing.AllocsPerRun(1, func() {
		reading := excerpt.New(place)
		if _, err := reading.Write(text); err != nil {
			t.Fatal(err)
		}
	})

	if allocations > mostAllocations {
		t.Fatalf("%v allocations to pass %d lines, want at most %d", allocations, passed, mostAllocations)
	}
}
