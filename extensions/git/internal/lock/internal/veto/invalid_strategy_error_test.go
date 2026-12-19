package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestInvalidStrategyErrorNamesTheValue(t *testing.T) {
	testutil.RequireEqual(t, veto.InvalidStrategyError{Value: "x"}.Error(), "lock: unknown merge strategy: x")
}
