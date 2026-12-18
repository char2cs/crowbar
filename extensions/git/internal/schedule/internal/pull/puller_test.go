package pull_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
)

func TestNewPullerListsFoldersThroughItsDeps(t *testing.T) {
	w := newWorld()
	w.folders.listErr = errFault
	if err := pull.New(w.deps()).PollForge(space); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
