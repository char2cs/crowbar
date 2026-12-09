package status_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

func TestExitErrorMessage(t *testing.T) {
	err := &status.ExitError{Op: "status", ExitCode: 128, Message: "fatal"}
	if got := err.Error(); got != "status: exit 128: fatal" {
		t.Fatalf("message = %q", got)
	}
}
