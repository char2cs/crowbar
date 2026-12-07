//go:build roundtrip

package roundtrip

import "testing"

func TestOperationsRoundTrip(t *testing.T) {
	requireScenario(t, "operations")
}
