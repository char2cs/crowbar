package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestErrWorkingUsesTheStopItFirstWording(t *testing.T) {
	if got, want := discard.ErrWorking.Error(), "a chat in here is still working; stop it first"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
