//go:build roundtrip

package roundtrip

import "testing"

func TestSecretRoundTrip(t *testing.T) {
	requireScenario(t, "secret")
}
