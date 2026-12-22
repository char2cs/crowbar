package legacyworld

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestWorld_HandsBackWhatItRead(t *testing.T) {
	w := World{
		snapshot: snapshot.Snapshot{Home: snapshot.Home{}},
		ledgers:  map[string][]ledgerrow.Row{"c1": {{ChatID: "c1", Seq: 1}}},
	}

	got, err := w.Snapshot(t.Context(), home.Home{})
	require.NoError(t, err)
	assert.Equal(t, w.snapshot, got)

	rows, err := w.Rows(t.Context(), "c1")
	require.NoError(t, err)
	assert.Equal(t, w.ledgers["c1"], rows)

	none, err := w.Rows(t.Context(), "missing")
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestWorld_ReportCountsReconcilesAgainstWhatItRead(t *testing.T) {
	w := World{snapshot: reportBefore()}

	got, err := w.ReportCounts(reportAfter())

	require.NoError(t, err)
	assert.Equal(t, int64(3), got.Threads)
	_, err = w.ReportCounts(migratetally.Counts{})
	require.ErrorIs(t, err, ErrReportMismatch)
}
