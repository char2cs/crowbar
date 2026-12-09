package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func runningTurnOf(
	t *testing.T,
	runnerID string,
) (
	st transcript.AliasLedgerState,
) {
	t.Helper()
	row, err := transcript.LedgerNewRow(ledger.KindTurnStarted, "turn-1", "", ledger.TurnStarted{RunnerID: runnerID})
	require.NoError(t, err)
	st.Apply(row)
	return st
}

func rowKinds(
	rows []transcript.AliasLedgerRow,
) (
	kinds []ledger.Kind,
) {
	kinds = make([]ledger.Kind, 0, len(rows))
	for _, row := range rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

func TestLedgerExit(t *testing.T) {
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
		want []ledger.Kind
	}{
		{"an idle thread", transcript.AliasLedgerState{}, []ledger.Kind{ledger.KindRunnerExited}},
		{"the runner's own running turn", runningTurnOf(t, "r1"), []ledger.Kind{ledger.KindTurnEnded, ledger.KindRunnerExited}},
		{"another runner's running turn", runningTurnOf(t, "r2"), []ledger.Kind{ledger.KindRunnerExited}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := transcript.LedgerExit(tt.st, transcript.AliasLedgerRunnerExited{RunnerID: "r1"}, transcript.LedgerReasonStopped)

			require.NoError(t, err)
			assert.Equal(t, tt.want, rowKinds(rows))
		})
	}
}
