package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerMoveAway(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		sessionID string
		toChat    string
	}{
		{"a session the thread never bound", "claude", "unknown", "chat-2"},
		{"another provider", "codex", "session-9", "chat-3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.MoveAway(ledger.State{}, tt.provider, tt.sessionID, tt.toChat, "r1")

			got, err := transcript.LedgerMoveAway(transcript.AliasLedgerState{}, tt.provider, tt.sessionID, tt.toChat, "r1")

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
