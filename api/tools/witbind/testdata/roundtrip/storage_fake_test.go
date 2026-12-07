//go:build roundtrip

package roundtrip

import "testing"

func TestStorageRoundTrip(t *testing.T) {
	requireScenario(t, "storage")
}
