package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestRefusedErrorReadsAsItsReason(t *testing.T) {
	refused := veto.RefusedError{Operation: scope.Remove, Reason: "workspace is locked"}
	testutil.RequireEqual(t, refused.Error(), "workspace is locked")
}
