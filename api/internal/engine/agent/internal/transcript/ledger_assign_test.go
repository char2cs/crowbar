package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerAssign(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		sessionID string
	}{
		{"a first session", "claude", "session-1"},
		{"another provider", "codex", "session-2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, err := transcript.LedgerAssign(transcript.AliasLedgerState{}, tt.provider, tt.sessionID)

			require.NoError(t, err)
			bound, err := transcript.LedgerDecodeBody[transcript.AliasLedgerSessionBound](row)
			require.NoError(t, err)
			assert.Equal(t, tt.provider, bound.Provider)
			assert.Equal(t, tt.sessionID, bound.SessionID)
		})
	}
}
