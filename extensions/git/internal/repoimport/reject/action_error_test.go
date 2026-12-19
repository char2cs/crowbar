package reject_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

func TestActionErrorKeepsUnexpectedFailuresAsTheyAre(t *testing.T) {
	w := rootfix.NewWorld()
	w.ListErr = rootfix.ErrBoom
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, `{"path":"/work/app"}`)
	if !errors.Is(err, rootfix.ErrBoom) {
		t.Fatalf("err = %v", err)
	}
}
