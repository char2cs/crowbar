package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestRefusedErrorCarriesTheRowAndReason(t *testing.T) {
	if got, want := (discard.RefusedError{Key: "wt:a", Reason: "locked"}).Error(), "discard: wt:a: locked"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
