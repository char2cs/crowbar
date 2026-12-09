package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerStopping(t *testing.T) {
	tests := []struct {
		name string
		st   transcript.AliasLedgerState
	}{
		{"an idle thread", transcript.AliasLedgerState{}},
		{"a running turn without subagents", runningTurnOf(t, "r1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := transcript.LedgerStopping(tt.st)

			require.NoError(t, err)
			assert.Empty(t, rows)
		})
	}
}
