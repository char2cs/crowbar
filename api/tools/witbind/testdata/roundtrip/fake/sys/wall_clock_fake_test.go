//go:build roundtrip

package sys_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
)

func TestWallClockRoundTrip(t *testing.T) {
	harness.Require(t, "wasi")
}
