package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func TestDiscardResumesWithTheCheckedStateOnly(t *testing.T) {
	cases := []discardCase{
		{
			name:  "a resume holding the checked state removes without checking again",
			setup: atRisk,
			request: discard.Request{
				Space: space, Key: bKey, Consent: discard.ConsentKeep, RetryState: checkedJSON,
			},
			wantCalls: removeB(),
		},
		{
			name:  "a resume with unreadable state checks again",
			setup: atRisk,
			request: discard.Request{
				Space: space, Key: bKey, Consent: discard.ConsentKeep, RetryState: "{",
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
		{
			name:  "state that is not checked checks again",
			setup: atRisk,
			request: discard.Request{
				Space: space, Key: bKey, RetryState: `{"checked":false}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
		{
			name:  "state of another kind checks again",
			setup: atRisk,
			request: discard.Request{
				Space: space, Key: bKey, RetryState: `{"kind":"integrate","checked":true}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []discard.RiskQuery{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
