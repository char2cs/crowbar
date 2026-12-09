package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerLose(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		sessionID string
	}{
		{"a session the thread never bound", "claude", "unknown"},
		{"another provider", "codex", "session-9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.Lose(ledger.State{}, tt.provider, tt.sessionID, transcript.LedgerReasonSessionLost, "r1")

			got, err := transcript.LedgerLose(transcript.AliasLedgerState{}, tt.provider, tt.sessionID, transcript.LedgerReasonSessionLost, "r1")

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
