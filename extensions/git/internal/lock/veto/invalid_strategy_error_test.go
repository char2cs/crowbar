package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

func TestInvalidStrategyErrorNamesTheValue(t *testing.T) {
	assertion.RequireEqual(t, veto.InvalidStrategyError{Value: "x"}.Error(), "lock: unknown merge strategy: x")
}
