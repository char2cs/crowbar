//go:build roundtrip

package sys_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
)

func TestFsRoundTrip(t *testing.T) {
	harness.Require(t, "fs")
}
