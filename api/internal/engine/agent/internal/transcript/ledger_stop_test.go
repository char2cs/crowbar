package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerStop(t *testing.T) {
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
		diff string
	}{
		{"an idle thread", transcript.AliasLedgerState{}, ""},
		{"a running turn", runningTurnOf(t, "r1"), "diff"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, wantErr := ledger.Stop(tt.st, tt.diff, "interrupted")

			got, err := transcript.LedgerStop(tt.st, tt.diff, "interrupted")

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
