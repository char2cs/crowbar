package legacymove_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_CountsRowsThatCarryTheDroppedFields(t *testing.T) {
	counted := migrate.Counts{"moves_requested": 1, "legacy_move_fields": 1}
	tests := map[string]struct {
		body string
		want migrate.Counts
	}{
		"a row without them":      {body: `{"phase":"requested","requestId":"a","to":"w3"}`, want: migrate.Counts{"moves_requested": 1}},
		"a row with a branch":     {body: `{"phase":"requested","requestId":"a","to":"w3","branch":"x"}`, want: counted},
		"a row with a base":       {body: `{"phase":"requested","requestId":"a","to":"w3","base":"abc"}`, want: counted},
		"a row with a repo":       {body: `{"phase":"requested","requestId":"a","to":"w3","repo":"r1"}`, want: counted},
		"a row with a branch-out": {body: `{"phase":"requested","requestId":"a","to":"w3","branchOut":true}`, want: counted},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			rows := []ledger.Row{{ChatID: "c2", Seq: 1, Kind: ledger.KindMove, Body: []byte(tc.body)}}

			require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), handofffix.LedgerFake{"c2": rows}, movefix.NewRecordedMoves()))

			cat, err := migration.Catalog()
			require.NoError(t, err)
			report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
			require.NoError(t, err)
			require.NotNil(t, report.Last)
			assert.Equal(t, tc.want, report.Last.Counts)
		})
	}
}
