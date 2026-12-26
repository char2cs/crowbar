package origin_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/origin"
)

func TestNewSyncerListsFoldersThroughItsDeps(t *testing.T) {
	w := newWorld()
	w.folders.listErr = errFault
	if err := origin.New(w.deps()).FetchOrigin(space); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
