package reject_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func TestActionErrorKeepsUnexpectedFailuresAsTheyAre(t *testing.T) {
	w := NewWorld()
	w.ListErr = w.Boom
	err := w.Invoke(t, "git.add-repo", invocation.Call{}, `{"path":"/work/app"}`)
	if !errors.Is(err, w.Boom) {
		t.Fatalf("err = %v", err)
	}
}
