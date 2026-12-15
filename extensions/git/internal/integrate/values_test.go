package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestEmptyValuesAreAccepted(t *testing.T) {
	w := newWorld()
	_, err := invoke(t, w, "git.merge", guest.Call{FolderKey: cKey}, "")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
}
