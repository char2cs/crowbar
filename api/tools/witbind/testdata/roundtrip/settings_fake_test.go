//go:build roundtrip

package roundtrip

import "testing"

func TestSettingsRoundTrip(t *testing.T) {
	requireScenario(t, "settings")
}
