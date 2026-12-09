package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardRefusesWithTheSummedWorkAtRisk(t *testing.T) {
	cases := []discardCase{
		{
			name:      "summed over the row and its unlocked descendants",
			setup:     atRisk,
			request:   request(aKey),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 1 unmerged commit"),
			wantRisks: subtreeQueries(),
		},
		{
			name:      "a failing assessment",
			setup:     failing("risks"),
			request:   request(aKey),
			wantErr:   requireIs(errBoom),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
