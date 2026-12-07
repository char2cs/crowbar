//go:build roundtrip

package roundtrip

import "testing"

func TestCallsRoundTrip(t *testing.T) {
	requireScenario(t, "calls")
}
