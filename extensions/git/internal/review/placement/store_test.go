package placement_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
)

func TestAStoreIsAllAListingNeeds(t *testing.T) {
	var store placement.Store = heldThreads{}

	held, err := store.List("o1")

	if err != nil || len(held) != 0 {
		t.Fatalf("got %+v %v", held, err)
	}
}
