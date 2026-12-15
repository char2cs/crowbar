package repoimport_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestActionErrorKeepsUnexpectedFailuresAsTheyAre(t *testing.T) {
	w := newWorld()
	w.listErr = errBoom
	err := w.invoke(t, "git.add-repo", guest.Call{}, `{"path":"/work/app"}`)
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v", err)
	}
}
