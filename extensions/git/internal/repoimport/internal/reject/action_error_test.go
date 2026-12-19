package reject_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

func TestActionErrorKeepsUnexpectedFailuresAsTheyAre(t *testing.T) {
	w := rig.NewWorld()
	w.ListErr = rig.ErrBoom
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, `{"path":"/work/app"}`)
	if !errors.Is(err, rig.ErrBoom) {
		t.Fatalf("err = %v", err)
	}
}
