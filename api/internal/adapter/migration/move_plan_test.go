package migration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_CountsWhatItIssuedAndWhatItDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgers := handoffLedger{
		"c2": plainMove(t, "w3"),
		"c3": {legacyMoveRow(t, 1, "req", ledger.MoveRequested, "feat", "abc", "w1")},
		"c5": plainMove(t, "w9"),
	}

	require.NoError(t, runMoves(t, h, newThreadsCorpus(t, h), ledgers, newRecordedMoves()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migrate.Counts{
		"moves_requested":    2,
		"moves_dropped":      1,
		"legacy_move_fields": 1,
	}, report.Last.Counts)
}
