package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestConflictErrorNamesTheRevision(t *testing.T) {
	testutil.RequireEqual(t, veto.ConflictError{Revision: 9}.Error(), "lock: storage revision conflict at 9")
}
