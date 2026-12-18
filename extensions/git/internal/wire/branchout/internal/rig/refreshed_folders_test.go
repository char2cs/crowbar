package rig

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestRefreshedFoldersRecordsKeysAndReturnsTheFailure(t *testing.T) {
	failure := errors.New("boom")
	refresher := &refreshedFolders{Failure: failure}
	err := refresher.Refresh("space", folder.Stored{Spec: folder.Spec{Key: "k"}})
	if !errors.Is(err, failure) || !slices.Equal(refresher.Keys, []string{"k"}) {
		t.Fatalf("Refresh = %v, keys = %v", err, refresher.Keys)
	}
}
