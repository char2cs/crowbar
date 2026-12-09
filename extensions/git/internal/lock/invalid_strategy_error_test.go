package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestInvalidStrategyErrorNamesTheValue(t *testing.T) {
	requireEqual(t, lock.InvalidStrategyError{Value: "x"}.Error(), "lock: unknown merge strategy: x")
}
