package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestConstraintRefusedErrorNamesTheReason(t *testing.T) {
	rootfix.RequireEqual(t, veto.ConstraintRefusedError{Reason: "no grant"}.Error(), "lock: constraint refused: no grant")
}
