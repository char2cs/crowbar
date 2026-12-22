package move_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread/move"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type failingLedger struct{}

func (failingLedger) Rows(
	context.Context,
	string,
) (
	[]ledgerrow.Row,
	error,
) {
	return nil, movefix.ErrLedgerUnreadable
}

func TestMoveImpl_ReissuesOnlyThePlainMovesWhoseTargetWasMigrated(t *testing.T) {
	h := testutil.FixtureHome(t)
	moves := movefix.NewRecordedMoves()
	ledgers := handofffix.LedgerFake{
		"c2":  movefix.PlainMove(t, "w3"),
		"c3":  movefix.PlainMove(t, "dw1"),
		"c5":  movefix.PlainMove(t, "w9"),
		"c6":  movefix.PlainMove(t, "nowhere"),
		"c8":  movefix.PlainMove(t, "w3"),
		"c10": movefix.PlainMove(t, ""),
		"c1": {
			handoffscanfix.LegacyMoveRow(t, 1, "req", ledgermove.Requested, "", "", "w1"),
			handoffscanfix.LegacyMoveRow(t, 2, "req", ledgermove.Done, "", "", "w1"),
		},
	}

	require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), ledgers, moves))

	assert.Equal(t, map[thread.ID]string{"c2": "w3", "c3": "r1"}, moves.Moves)
}

func TestMoveImpl_ARerunAfterAFailureIssuesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	moves := movefix.NewRecordedMoves()
	moves.FailAt = "c3"
	ledgers := handofffix.LedgerFake{"c2": movefix.PlainMove(t, "w3"), "c3": movefix.PlainMove(t, "w1"), "c5": movefix.PlainMove(t, "w8")}

	err := movefix.RunMoves(t, h, corpus, ledgers, moves)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, movefix.ErrMoveRefused.Error())

	require.NoError(t, movefix.RunMoves(t, h, corpus, ledgers, moves))

	assert.ElementsMatch(t, []string{"c2", "c3", "c5"}, moves.Calls)
}

func TestMoveImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("chats unreadable")
	tests := map[string]struct {
		chats   func(folderfix.FoldersCorpus) ownership.Chats
		ledgers handoffrecord.Ledger
		want    string
	}{
		"the chats": {
			chats:   func(folderfix.FoldersCorpus) ownership.Chats { return folderfix.RecordedChats{Err: errChats} },
			ledgers: handofffix.LedgerFake{},
			want:    errChats.Error(),
		},
		"a ledger": {
			chats:   func(c folderfix.FoldersCorpus) ownership.Chats { return c.Chats },
			ledgers: failingLedger{},
			want:    movefix.ErrLedgerUnreadable.Error(),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := threadfix.NewThreadsCorpus(t, h)
			moves := movefix.NewRecordedMoves()
			testutil.WriteFile(t, h, "state/view.db", "rows")
			impl := move.Impl(spacefix.SnapshotSource{Home: corpus.Home}, tc.chats(corpus), tc.ledgers, moves)

			_, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

			require.ErrorContains(t, err, tc.want)
			assert.Empty(t, moves.Calls)
		})
	}
}

func TestMoveImpl_AHomeWithoutALegacyStoreIssuesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	moves := movefix.NewRecordedMoves()
	impl := move.Impl(spacefix.SnapshotSource{Home: corpus.Home}, corpus.Chats, handofffix.LedgerFake{"c2": movefix.PlainMove(t, "w3")}, moves)

	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, moves.Calls)
}

func TestMoveImpl_CountsWhatItIssuedAndWhatItDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	ledgers := handofffix.LedgerFake{
		"c2": movefix.PlainMove(t, "w3"),
		"c3": {handoffscanfix.LegacyMoveRow(t, 1, "req", ledgermove.Requested, "feat", "abc", "w1")},
		"c5": movefix.PlainMove(t, "w9"),
	}

	require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), ledgers, movefix.NewRecordedMoves()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migratetally.Counts{
		"moves_requested":    2,
		"moves_dropped":      1,
		"legacy_move_fields": 1,
	}, report.Last.Counts)
}
