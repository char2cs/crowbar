package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestConflictErrorNamesTheRevision(t *testing.T) {
	RequireEqual(t, veto.ConflictError{Revision: 9}.Error(), "lock: storage revision conflict at 9")
}
