package place_test

import (
	"reflect"
	"testing"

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
