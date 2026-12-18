package veto_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestInvalidStrategyErrorNamesTheValue(t *testing.T) {
	rootfix.RequireEqual(t, veto.InvalidStrategyError{Value: "x"}.Error(), "lock: unknown merge strategy: x")
}
