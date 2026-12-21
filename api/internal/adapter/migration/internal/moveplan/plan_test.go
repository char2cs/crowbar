package moveplan_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_CountsWhatItIssuedAndWhatItDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgers := handofffix.LedgerFake{
		"c2": movefix.PlainMove(t, "w3"),
		"c3": {handoffscanfix.LegacyMoveRow(t, 1, "req", move.Requested, "feat", "abc", "w1")},
		"c5": movefix.PlainMove(t, "w9"),
	}

	require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), ledgers, movefix.NewRecordedMoves()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, setting.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migratetally.Counts{
		"moves_requested":    2,
		"moves_dropped":      1,
		"legacy_move_fields": 1,
	}, report.Last.Counts)
}
