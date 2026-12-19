package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestConstraintRefusedErrorNamesTheReason(t *testing.T) {
	rig.RequireEqual(t, veto.ConstraintRefusedError{Reason: "no grant"}.Error(), "lock: constraint refused: no grant")
}
