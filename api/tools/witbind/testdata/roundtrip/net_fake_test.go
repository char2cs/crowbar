//go:build roundtrip

package roundtrip

import "testing"

func TestNetRoundTrip(t *testing.T) {
	requireScenario(t, "net")
}
