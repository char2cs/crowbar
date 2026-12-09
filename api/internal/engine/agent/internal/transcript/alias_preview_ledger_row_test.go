package transcript_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestPreviewLedgerRow(t *testing.T) {
	big, err := ledger.NewRow(ledger.KindToolCall, "T1", "", ledger.ToolCall{
		ToolID: "tool", Phase: ledger.ToolPost, Name: "edit", Diff: strings.Repeat("+line\n", 5000),
	})
	require.NoError(t, err)
	small, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{RequestID: "T1"})
	require.NoError(t, err)
	tests := []struct {
		name    string
		row     transcript.AliasLedgerRow
		limit   int
		changed bool
	}{
		{"an oversized tool body is trimmed", big, 100, true},
		{"a body within the limit is kept", big, 1 << 20, false},
		{"a kind without previewed fields is kept", small, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := transcript.PreviewLedgerRow(tt.row, tt.limit)
			assert.Equal(t, tt.changed, len(got.Body) < len(tt.row.Body))
			assert.Equal(t, ledger.Preview(tt.row, tt.limit), got)
		})
	}
}
