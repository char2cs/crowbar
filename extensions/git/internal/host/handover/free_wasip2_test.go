//go:build wasip2

package handover_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

func TestFreeIgnoresAnAbsentBuffer(t *testing.T) {
	handover.Free(nil)
}
