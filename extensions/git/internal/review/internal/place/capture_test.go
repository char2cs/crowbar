package place_test

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/place"
)

func TestCaptureKeepsTheLinesAndTheirContext(t *testing.T) {
	lines := place.Lines("a\r\nb\nc\nd\ne\nf\n")

	got := place.Capture(lines, 2, 2)

	want := &discussion.Anchor{Before: []string{"a"}, Lines: []string{"b"}, After: []string{"c", "d", "e"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCaptureHasNothingToKeepOutsideTheText(t *testing.T) {
	if got := place.Capture(place.Lines(""), 1, 1); got != nil {
		t.Fatalf("got %+v", got)
	}
}

func TestLinesCapsWhatAnAnchorStoresOfALongLine(t *testing.T) {
	long := strings.Repeat("é", 1000)

	got := place.Capture(place.Lines(long+"\n"+long), 1, 1)

	stored := len(got.Lines[0]) + len(got.After[0])
	if stored > 400 || !utf8.ValidString(got.Lines[0]) {
		t.Fatalf("stored %d bytes", stored)
	}
}

func longRows(names ...string) string {
	head := strings.Repeat("x", 250)
	return head + strings.Join(names, "\n"+head) + "\n"
}

func TestALongLineIsMatchedByAllOfItNotByItsBeginning(t *testing.T) {
	cases := []struct {
		name  string
		after string
		line  int
	}{
		{name: "a row inserted above", after: longRows("a", "new", "b", "c", "d"), line: 4},
		{name: "the row itself changed", after: longRows("a", "b", "changed", "d")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireFound(t, longRows("a", "b", "c", "d"), tc.after, tc.line)
		})
	}
}

func requireFound(
	t *testing.T,
	before string,
	after string,
	line int,
) {
	t.Helper()
	anchor := place.Capture(place.Lines(before), 3, 3)

	got, ok := place.Find(place.NewIndex(after), *anchor, 3)

	unexpected := got != line || ok != (line != 0)
	if unexpected {
		t.Fatalf("got %d %v, want %d", got, ok, line)
	}
}
