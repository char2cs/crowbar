//go:build roundtrip

package roundtrip

import "testing"

func TestSpacesRoundTrip(t *testing.T) {
	requireScenario(t, "spaces")
}
