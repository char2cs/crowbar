//go:build roundtrip

package roundtrip

import "testing"

func TestProcessRoundTrip(t *testing.T) {
	requireScenario(t, "process")
}
