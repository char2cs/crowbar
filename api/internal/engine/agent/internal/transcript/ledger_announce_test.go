package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerAnnounce(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		servers []string
	}{
		{"a fresh session", "", nil},
		{"a moved session", "chat-1", []string{"crowbar"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.Announce(ledger.State{}, "claude", "s1", tt.owner, "relay", tt.servers)

			got, err := transcript.LedgerAnnounce(transcript.AliasLedgerState{}, "claude", "s1", tt.owner, "relay", tt.servers)

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
			assert.NotEmpty(t, got)
		})
	}
}
