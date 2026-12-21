//go:build roundtrip

package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
)

func TestInteropRoundTrip(t *testing.T) {
	harness.Require(t, "interop")
}
