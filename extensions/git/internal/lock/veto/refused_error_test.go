package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	refused := veto.RefusedError{Operation: scope.Remove, Reason: "workspace is locked"}
	rootfix.RequireEqual(t, refused.Error(), "workspace is locked")
}
