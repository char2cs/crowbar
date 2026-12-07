//go:build roundtrip

package roundtrip

import "testing"

func TestThreadsRoundTrip(t *testing.T) {
	requireScenario(t, "threads")
}
