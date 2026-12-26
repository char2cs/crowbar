package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
)

func TestErrWorkingUsesTheStopItFirstWording(t *testing.T) {
	if got, want := fault.ErrWorking.Error(), "a chat in here is still working; stop it first"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
