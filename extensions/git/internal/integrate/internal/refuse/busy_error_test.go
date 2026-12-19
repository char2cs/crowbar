package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

func TestBusyErrorNamesTheFolder(t *testing.T) {
	err := refuse.BusyError{Key: "wt:a"}
	if err.Error() != "Something in here is busy; try again when it is done: wt:a" {
		t.Fatalf("error = %q", err.Error())
	}
}
