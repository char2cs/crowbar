package script

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func TestRefreshedFoldersRecordsKeysAndReturnsTheFailure(t *testing.T) {
	failure := errors.New("boom")
	refresher := &Refresh{Failure: failure}
	err := refresher.Refresh("space", store.Stored{Spec: record.Spec{Key: "k"}})
	if !errors.Is(err, failure) || !slices.Equal(refresher.Keys, []string{"k"}) {
		t.Fatalf("Refresh = %v, keys = %v", err, refresher.Keys)
	}
}
