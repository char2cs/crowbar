package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerResolveAsk(t *testing.T) {
	tests := []struct {
		name       string
		resolution string
		optionIDs  []string
	}{
		{"an unknown ask answered", transcript.LedgerResolutionAnswered, []string{"opt"}},
		{"an unknown ask proceeded", transcript.LedgerResolutionProceeded, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := transcript.AliasLedgerState{}
			want, wantErr := ledger.ResolveAsk(st, "ask-1", tt.resolution, tt.optionIDs)

			got, err := transcript.LedgerResolveAsk(st, "ask-1", tt.resolution, tt.optionIDs)

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
