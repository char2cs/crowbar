package movefix

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	ErrMoveRefused      = errors.New("threads refused the move")
	ErrLedgerUnreadable = errors.New("ledger unreadable")
)

func NewRecordedMoves() *recordedMoves {
	return &recordedMoves{Moves: map[thread.ID]string{}}
}

func RunMoves(
	t *testing.T,
	h home.Home,
	corpus folderfix.FoldersCorpus,
	ledgers move.Ledger,
	threads move.Threads,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Impl{Apply: spacefix.SkipStep}
	}
	impls[step.SplitViewDB] = SplitAway(t, h)
	impls[step.HandOff] = move.Impl(spacefix.SnapshotSource{Home: corpus.Home}, corpus.Chats, ledgers, threads)
	return fixture.RunAll(context.Background(), sess, impls)
}

func SplitAway(
	t *testing.T,
	h home.Home,
) apply.Impl {
	t.Helper()
	return apply.Impl{Apply: func(
		context.Context,
		migratestep.Env,
		*savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		testutil.WriteFile(t, h, "state/store/space.db", "rows")
		return nil, os.Remove(filepath.Join(h.State(), "view.db"))
	}}
}

func PlainMove(
	t *testing.T,
	to string,
) []row.Row {
	t.Helper()
	return []row.Row{handoffscanfix.LegacyMoveRow(t, 1, "req", ledgermove.Requested, "", "", to)}
}
