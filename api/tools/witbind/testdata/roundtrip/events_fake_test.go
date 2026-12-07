//go:build roundtrip

package roundtrip

import "testing"

func TestEventsRoundTrip(t *testing.T) {
	requireScenario(t, "events")
}
