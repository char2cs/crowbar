package place_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/place"
)

func TestAnAnchorOfRepeatedLinesIsFoundWhereItsContextIs(t *testing.T) {
	anchor := place.Capture(place.Lines("a\nx\nb\nx"), 2, 2)

	got, ok := place.Find(place.NewIndex("x\na\nx\nb\nx"), *anchor, 1)

	if !ok || got != 3 {
		t.Fatalf("got %d %v, want 3", got, ok)
	}
}
