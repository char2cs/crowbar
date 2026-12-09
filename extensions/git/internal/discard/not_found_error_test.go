package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestNotFoundErrorNamesTheRow(t *testing.T) {
	if got, want := (discard.NotFoundError{Key: "wt:a"}).Error(), "discard: no such row: wt:a"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
}
