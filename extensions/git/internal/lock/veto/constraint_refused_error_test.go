package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

func TestConstraintRefusedErrorNamesTheReason(t *testing.T) {
	assertion.RequireEqual(t, veto.ConstraintRefusedError{Reason: "no grant"}.Error(), "lock: constraint refused: no grant")
}
