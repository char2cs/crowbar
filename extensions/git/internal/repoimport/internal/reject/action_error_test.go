package reject_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

func TestActionErrorKeepsUnexpectedFailuresAsTheyAre(t *testing.T) {
	w := importworld.NewWorld()
	w.ListErr = w.Boom
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, `{"path":"/work/app"}`)
	if !errors.Is(err, w.Boom) {
		t.Fatalf("err = %v", err)
	}
}
