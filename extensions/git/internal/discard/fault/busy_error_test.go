package fault_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
)

func TestBusyErrorNamesTheRow(t *testing.T) {
	if got := (fault.BusyError{Key: "wt:a"}).Error(); !strings.HasSuffix(got, "wt:a") {
		t.Fatalf("error = %q", got)
	}
}
