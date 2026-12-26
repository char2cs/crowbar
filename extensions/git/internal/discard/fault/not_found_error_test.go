package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
)

func TestNotFoundErrorNamesTheRow(t *testing.T) {
	if got, want := (fault.NotFoundError{Key: "wt:a"}).Error(), "discard: no such row: wt:a"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
