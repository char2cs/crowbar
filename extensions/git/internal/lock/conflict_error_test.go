package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestConflictErrorNamesTheRevision(t *testing.T) {
	requireEqual(t, lock.ConflictError{Revision: 9}.Error(), "lock: storage revision conflict at 9")
}
