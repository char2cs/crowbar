package rig

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestStoredFoldersReturnsTheStoredListAndFailure(t *testing.T) {
	failure := errors.New("boom")
	listing := StoredFolders{Stored: []folder.Stored{{}}, Failure: failure}
	got, err := listing.List("space")
	if len(got) != 1 || !errors.Is(err, failure) {
		t.Fatalf("List = %v, %v", got, err)
	}
}
