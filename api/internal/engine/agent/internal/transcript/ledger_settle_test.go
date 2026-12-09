package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerSettle(t *testing.T) {
	everything := func(transcript.AliasLedgerPrompt) bool { return true }
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
	}{
		{"an idle thread", transcript.AliasLedgerState{}},
		{"a thread with a running turn", runningTurnOf(t, "r1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.Settle(tt.st, everything, transcript.LedgerReasonDaemonRestart)

			got, err := transcript.LedgerSettle(tt.st, everything, transcript.LedgerReasonDaemonRestart)

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
