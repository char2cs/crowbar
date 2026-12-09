package integrate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestBusyErrorNamesTheFolder(t *testing.T) {
	err := integrate.BusyError{Key: "wt:a"}
	if err.Error() != "Something in here is busy; try again when it is done: wt:a" {
		t.Fatalf("error = %q", err.Error())
	}
}
