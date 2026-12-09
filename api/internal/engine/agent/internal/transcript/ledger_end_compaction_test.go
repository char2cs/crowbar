package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestLedgerEndCompaction(t *testing.T) {
	started, err := transcript.LedgerNewRow(transcript.LedgerKindMarker, "", "",
		ledger.Marker{Kind: ledger.MarkerCompactionStarted, ProviderTurnID: "pt-1"})
	require.NoError(t, err)
	open := ledger.State{}
	open.Apply(started)
	tests := []struct {
		name string
		st   ledger.State
		want int
	}{
		{name: "an open compaction gets its end marker", st: open, want: 1},
		{name: "no compaction writes nothing", st: ledger.State{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := transcript.LedgerEndCompaction(tc.st)
			require.NoError(t, err)
			require.Len(t, rows, tc.want)
		})
	}
}
