//go:build roundtrip

package roundtrip

import "testing"

func TestWallClockRoundTrip(t *testing.T) {
	requireScenario(t, "wasi")
}
