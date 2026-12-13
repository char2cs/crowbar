package migration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	errMoveRefused      = errors.New("threads refused the move")
	errLedgerUnreadable = errors.New("ledger unreadable")
)

type recordedMoves struct {
	moves  map[domain.ThreadID]string
	calls  []string
	failAt domain.ThreadID
	failed bool
}

func newRecordedMoves() *recordedMoves {
	return &recordedMoves{moves: map[domain.ThreadID]string{}}
}

func (r *recordedMoves) Move(
	_ context.Context,
	thread domain.ThreadID,
	folder string,
) error {
	if r.failAt == thread && !r.failed {
		r.failed = true
		return errMoveRefused
	}
	r.calls = append(r.calls, thread.String())
	r.moves[thread] = folder
	return nil
}

type failingLedger struct{}

func (failingLedger) Rows(
	context.Context,
	string,
) (
	[]ledger.Row,
	error,
) {
	return nil, errLedgerUnreadable
}

func runMoves(
	t *testing.T,
	h home.Home,
	corpus foldersCorpus,
	ledgers migration.MoveLedger,
	threads migration.MoveThreads,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[migration.StepSplitViewDB] = splitAway(t, h)
	impls[migration.StepHandOff] = migration.MoveImpl(snapshotSource{home: corpus.home}, corpus.chats, ledgers, threads)
	return migration.RunAll(context.Background(), sess, impls)
}

func splitAway(
	t *testing.T,
	h home.Home,
) migrate.Impl {
	t.Helper()
	return migrate.Impl{Apply: func(
		context.Context,
		migrate.Env,
		*migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		testutil.WriteFile(t, h, "state/store/space.db", "rows")
		return nil, os.Remove(filepath.Join(h.State(), "view.db"))
	}}
}

func plainMove(
	t *testing.T,
	to string,
) []ledger.Row {
	t.Helper()
	return []ledger.Row{legacyMoveRow(t, 1, "req", ledger.MoveRequested, "", "", to)}
}

func TestMoveImpl_ReissuesOnlyThePlainMovesWhoseTargetWasMigrated(t *testing.T) {
	h := testutil.FixtureHome(t)
	moves := newRecordedMoves()
	ledgers := handoffLedger{
		"c2":  plainMove(t, "w3"),
		"c3":  plainMove(t, "dw1"),
		"c5":  plainMove(t, "w9"),
		"c6":  plainMove(t, "nowhere"),
		"c8":  plainMove(t, "w3"),
		"c10": plainMove(t, ""),
		"c1": {
			legacyMoveRow(t, 1, "req", ledger.MoveRequested, "", "", "w1"),
			legacyMoveRow(t, 2, "req", ledger.MoveDone, "", "", "w1"),
		},
	}

	require.NoError(t, runMoves(t, h, newThreadsCorpus(t, h), ledgers, moves))

	assert.Equal(t, map[domain.ThreadID]string{"c2": "w3", "c3": "r1"}, moves.moves)
}

func TestMoveImpl_ARerunAfterAFailureIssuesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	moves := newRecordedMoves()
	moves.failAt = "c3"
	ledgers := handoffLedger{"c2": plainMove(t, "w3"), "c3": plainMove(t, "w1"), "c5": plainMove(t, "w8")}

	err := runMoves(t, h, corpus, ledgers, moves)
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errMoveRefused.Error())

	require.NoError(t, runMoves(t, h, corpus, ledgers, moves))

	assert.ElementsMatch(t, []string{"c2", "c3", "c5"}, moves.calls)
}

func TestMoveImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("chats unreadable")
	tests := map[string]struct {
		chats   func(foldersCorpus) migration.FolderChats
		ledgers migration.MoveLedger
		want    string
	}{
		"the chats": {
			chats:   func(foldersCorpus) migration.FolderChats { return recordedChats{err: errChats} },
			ledgers: handoffLedger{},
			want:    errChats.Error(),
		},
		"a ledger": {
			chats:   func(c foldersCorpus) migration.FolderChats { return c.chats },
			ledgers: failingLedger{},
			want:    errLedgerUnreadable.Error(),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := newThreadsCorpus(t, h)
			moves := newRecordedMoves()
			testutil.WriteFile(t, h, "state/view.db", "rows")
			impl := migration.MoveImpl(snapshotSource{home: corpus.home}, tc.chats(corpus), tc.ledgers, moves)

			_, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

			require.ErrorContains(t, err, tc.want)
			assert.Empty(t, moves.calls)
		})
	}
}

func TestMoveImpl_AHomeWithoutALegacyStoreIssuesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	moves := newRecordedMoves()
	impl := migration.MoveImpl(snapshotSource{home: corpus.home}, corpus.chats, handoffLedger{"c2": plainMove(t, "w3")}, moves)

	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, moves.calls)
}
