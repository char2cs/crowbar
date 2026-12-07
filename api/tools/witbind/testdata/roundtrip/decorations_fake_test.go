//go:build roundtrip

package roundtrip

import "testing"

func TestDecorationsRoundTrip(t *testing.T) {
	requireScenario(t, "decorations")
}
