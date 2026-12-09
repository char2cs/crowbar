package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerNewRow(t *testing.T) {
	tests := []struct {
		name   string
		kind   transcript.AliasLedgerKind
		turnID string
		scope  string
		body   transcript.AliasLedgerMarker
	}{
		{"a marker", transcript.LedgerKindMarker, "", "", transcript.AliasLedgerMarker{Kind: transcript.LedgerMarkerWarning, Detail: "careful"}},
		{"a scoped marker of a turn", transcript.LedgerKindMarker, "turn-1", "scope-1", transcript.AliasLedgerMarker{Kind: transcript.LedgerMarkerFromRecord}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, err := transcript.LedgerNewRow(tt.kind, tt.turnID, tt.scope, tt.body)

			require.NoError(t, err)
			assert.Equal(t, tt.kind, row.Kind)
			assert.Equal(t, tt.turnID, row.TurnID)
			assert.Equal(t, tt.scope, row.Scope)
			decoded, err := transcript.LedgerDecodeBody[transcript.AliasLedgerMarker](row)
			require.NoError(t, err)
			assert.Equal(t, tt.body, decoded)
		})
	}
}

func TestLedgerNewRow_UnencodableBody(t *testing.T) {
	_, err := transcript.LedgerNewRow(transcript.LedgerKindMarker, "", "", make(chan int))

	assert.Error(t, err)
}
