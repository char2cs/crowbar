package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestConflictErrorNamesTheRevision(t *testing.T) {
	rig.RequireEqual(t, veto.ConflictError{Revision: 9}.Error(), "lock: storage revision conflict at 9")
}
