package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerLeave(t *testing.T) {
	isCommand := func(string) bool { return false }
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
		want []ledger.Kind
	}{
		{"an idle thread", transcript.AliasLedgerState{}, []ledger.Kind{}},
		{"the runner's own running turn", runningTurnOf(t, "r1"), []ledger.Kind{ledger.KindTurnEnded}},
		{"another runner's running turn", runningTurnOf(t, "r2"), []ledger.Kind{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := transcript.LedgerLeave(tt.st, "r1", isCommand)

			require.NoError(t, err)
			assert.Equal(t, tt.want, rowKinds(rows))
		})
	}
}
