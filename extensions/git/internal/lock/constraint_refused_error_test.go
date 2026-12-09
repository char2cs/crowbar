package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestConstraintRefusedErrorNamesTheReason(t *testing.T) {
	requireEqual(t, lock.ConstraintRefusedError{Reason: "no grant"}.Error(), "lock: constraint refused: no grant")
}
