//go:build roundtrip

package roundtrip

import "testing"

func TestFsRoundTrip(t *testing.T) {
	requireScenario(t, "fs")
}
