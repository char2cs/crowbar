//go:build roundtrip

package roundtrip

import "testing"

func TestFoldersRoundTrip(t *testing.T) {
	requireScenario(t, "folders")
}
