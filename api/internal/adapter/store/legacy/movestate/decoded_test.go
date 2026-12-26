package movestate_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_CountsRowsThatCarryTheDroppedFields(t *testing.T) {
	counted := tally.Counts{"moves_requested": 1, "legacy_move_fields": 1}
	tests := map[string]struct {
		body string
		want tally.Counts
	}{
		"a row without them":      {body: `{"phase":"requested","requestId":"a","to":"w3"}`, want: tally.Counts{"moves_requested": 1}},
		"a row with a branch":     {body: `{"phase":"requested","requestId":"a","to":"w3","branch":"x"}`, want: counted},
		"a row with a base":       {body: `{"phase":"requested","requestId":"a","to":"w3","base":"abc"}`, want: counted},
		"a row with a repo":       {body: `{"phase":"requested","requestId":"a","to":"w3","repo":"r1"}`, want: counted},
		"a row with a branch-out": {body: `{"phase":"requested","requestId":"a","to":"w3","branchOut":true}`, want: counted},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			rows := []ledgerrow.Row{{ChatID: "c2", Seq: 1, Kind: ledgerrow.KindMove, Body: []byte(tc.body)}}

			require.NoError(t, RunMoves(t, h, threadcorpus.NewThreadsCorpus(t, h), handoffcorpus.LedgerFake{"c2": rows}, threadcorpus.NewRecordedMoves()))

			cat, err := migration.Catalog()
			require.NoError(t, err)
			report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
			require.NoError(t, err)
			require.NotNil(t, report.Last)
			assert.Equal(t, tc.want, report.Last.Counts)
		})
	}
}

type discardHandoff struct{}

func (discardHandoff) Put(
	context.Context,
	string,
	[]byte,
) error {
	return nil
}

func RunMoves(
	t *testing.T,
	h home.Home,
	corpus foldercorpus.FoldersCorpus,
	ledgers handoffrecord.Ledger,
	threads interface {
		Move(
			ctx context.Context,
			thread thread.ID,
			folder string,
		) error
	},
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.SplitViewDBStep: threadcorpus.SplitAway(t, h),
		viewhome.HandOffStep: migration.ImplsOver(
			migration.ImplArgs{Handoff: discardHandoff{}, Moves: threads},
			migration.LegacySources{
				Snapshots: &movesOnly{corpus: spacecorpus.SnapshotSource{Home: corpus.Home}},
				Chats:     corpus.Chats,
				Ledger:    func(home.Home) handoffrecord.Ledger { return ledgers },
			},
		)[viewhome.HandOffStep],
	})
}

type movesOnly struct {
	corpus spacecorpus.SnapshotSource
	read   bool
}

func (m *movesOnly) Snapshot(
	ctx context.Context,
	h home.Home,
) (
	snapshot.Snapshot,
	error,
) {
	if !m.read {
		m.read = true
		return snapshot.Snapshot{}, nil
	}
	return m.corpus.Snapshot(ctx, h)
}
