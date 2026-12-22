package view_test

import (
	"slices"
	"testing"

	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/view"
)

func TestIgnoreViewListsAndReads(t *testing.T) {
	shown := view.Ignore(seeded(t))
	got, err := shown.ReadDir("/repo")
	want := []listing.Entry{{Name: "b.txt"}, {Name: "sub", Dir: true}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	content, err := shown.ReadFile("/repo/b.txt")
	if err != nil || string(content) != "data" {
		t.Fatalf("got %q, %v", content, err)
	}
}
