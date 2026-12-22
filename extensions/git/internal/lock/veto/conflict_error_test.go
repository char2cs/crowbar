package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

func TestConflictErrorNamesTheRevision(t *testing.T) {
	assertion.RequireEqual(t, veto.ConflictError{Revision: 9}.Error(), "lock: storage revision conflict at 9")
}
