package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerEndTurn(t *testing.T) {
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
		want []ledger.Kind
	}{
		{"no running turn", transcript.AliasLedgerState{}, []ledger.Kind{}},
		{"a running turn", runningTurnOf(t, "r1"), []ledger.Kind{ledger.KindTurnEnded}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := transcript.LedgerEndTurn(tt.st, transcript.LedgerTurnStatusInterrupted, transcript.LedgerReasonRetracted)

			require.NoError(t, err)
			assert.Equal(t, tt.want, rowKinds(rows))
		})
	}
}
