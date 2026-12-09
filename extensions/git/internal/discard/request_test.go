package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestRequestConsentDecidesWhetherTheCheckRuns(t *testing.T) {
	cases := []discardCase{
		{
			name:      "an absent consent checks like keep",
			setup:     atRisk,
			request:   request(bKey),
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
		{
			name:      "keep checks",
			setup:     atRisk,
			request:   withConsent(request(bKey), discard.ConsentKeep),
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
