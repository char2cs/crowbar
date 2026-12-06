package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

func TestTally(t *testing.T) {
	tests := []struct {
		name      string
		counted   int
		missed    int
		wantTally registry.Tally
		wantRatio float64
	}{
		{name: "empty", wantRatio: 0},
		{name: "one of two", counted: 1, missed: 1, wantTally: registry.Tally{Covered: 1, Total: 2}, wantRatio: 0.5},
		{name: "all", counted: 2, wantTally: registry.Tally{Covered: 2, Total: 2}, wantRatio: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tally := tallyOf(tc.counted, tc.missed)
			require.Equal(t, tc.wantTally, tally)
			require.InDelta(t, tc.wantRatio, tally.Ratio(), 0.0001)
		})
	}
}

func tallyOf(
	counted int,
	missed int,
) (tally registry.Tally) {
	for range counted {
		tally = tally.Counted()
	}
	for range missed {
		tally = tally.Missed()
	}
	return tally
}
