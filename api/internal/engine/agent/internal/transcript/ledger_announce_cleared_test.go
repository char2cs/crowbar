package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerAnnounceCleared(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		sessionID string
	}{
		{"claude", "claude", "s1"},
		{"codex", "codex", "s2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.AnnounceCleared(ledger.State{}, tt.provider, tt.sessionID)

			got, err := transcript.LedgerAnnounceCleared(transcript.AliasLedgerState{}, tt.provider, tt.sessionID)

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
			assert.NotEmpty(t, got)
		})
	}
}
