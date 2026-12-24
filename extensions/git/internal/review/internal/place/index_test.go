package place_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/place"
)

func TestNewIndexKeepsTheLinesOfTheText(t *testing.T) {
	got := place.NewIndex("a\nb\na\n").Lines()

	if !slices.Equal(got, []string{"a", "b", "a"}) {
		t.Fatalf("got %q", got)
	}
}
