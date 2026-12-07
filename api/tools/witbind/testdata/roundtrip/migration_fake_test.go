//go:build roundtrip

package roundtrip

import "testing"

func TestMigrationRoundTrip(t *testing.T) {
	requireScenario(t, "migration")
}
