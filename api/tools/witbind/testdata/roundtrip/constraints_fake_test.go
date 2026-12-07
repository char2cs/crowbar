//go:build roundtrip

package roundtrip

import "testing"

func TestConstraintsRoundTrip(t *testing.T) {
	requireScenario(t, "constraints")
}
