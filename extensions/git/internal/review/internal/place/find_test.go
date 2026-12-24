package place_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/place"
)

func TestFindAnswersTheLineTheAnchorStartsOn(t *testing.T) {
	anchor := place.Capture(place.Lines("a\nb\nc"), 2, 2)

	got, ok := place.Find(place.NewIndex("x\na\nb\nc"), *anchor, 2)

	if !ok || got != 3 {
		t.Fatalf("got %d %v, want 3", got, ok)
	}
}
