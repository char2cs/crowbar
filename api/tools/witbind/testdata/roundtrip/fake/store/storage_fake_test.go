//go:build roundtrip

package store_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
)

func TestStorageRoundTrip(t *testing.T) {
	harness.Require(t, "storage")
}
