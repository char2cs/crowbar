package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerDecodeBody(t *testing.T) {
	tests := []struct {
		name    string
		row     transcript.AliasLedgerRow
		want    transcript.AliasLedgerSessionBound
		wantErr bool
	}{
		{
			name: "a session binding",
			row:  transcript.AliasLedgerRow{Kind: "session_bound", Body: []byte(`{"provider":"claude","sessionId":"s-1"}`)},
			want: transcript.AliasLedgerSessionBound{Provider: "claude", SessionID: "s-1"},
		},
		{
			name:    "a body that is not json",
			row:     transcript.AliasLedgerRow{Kind: "session_bound", Body: []byte(`nope`)},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := transcript.LedgerDecodeBody[transcript.AliasLedgerSessionBound](tt.row)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.want, got)
		})
	}
}
