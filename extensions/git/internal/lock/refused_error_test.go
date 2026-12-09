package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	refused := lock.RefusedError{Operation: lock.Remove, Reason: "workspace is locked"}
	requireEqual(t, refused.Error(), "workspace is locked")
}
