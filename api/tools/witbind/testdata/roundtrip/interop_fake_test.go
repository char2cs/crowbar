//go:build roundtrip

package roundtrip

import "testing"

func TestInteropRoundTrip(t *testing.T) {
	requireScenario(t, "interop")
}
