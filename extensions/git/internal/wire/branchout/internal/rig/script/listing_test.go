package script

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func TestListingReturnsTheStoredListAndFailure(t *testing.T) {
	failure := errors.New("boom")
	listing := Listing{Stored: []store.Stored{{}}, Failure: failure}
	got, err := listing.List("space")
	if len(got) != 1 || !errors.Is(err, failure) {
		t.Fatalf("List = %v, %v", got, err)
	}
}
