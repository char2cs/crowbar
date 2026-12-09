package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerSettleOrphaned(t *testing.T) {
	tests := []struct {
		name string
		live func(string) bool
	}{
		{"every runner gone", func(string) bool { return false }},
		{"every runner alive", func(string) bool { return true }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := runningTurnOf(t, "r1")
			want, wantErr := ledger.SettleOrphaned(st, tt.live)

			got, err := transcript.LedgerSettleOrphaned(st, tt.live)

			require.Equal(t, wantErr, err)
			assert.Equal(t, want, got)
		})
	}
}
