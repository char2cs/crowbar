package pending_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/pendingfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_CountsWhatItCarried(t *testing.T) {
	h := testutil.FixtureHome(t)
	pendingfix.WritePending(t, h)

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(1), report.Last.Counts["deleting_projects"])
	assert.Equal(t, int64(1), report.Last.Counts["deleting_repos"])
	assert.Equal(t, int64(4), report.Last.Counts["tombstones"])
	assert.Equal(t, int64(1), report.Last.Counts["rehung"])
	assert.Equal(t, int64(1), report.Last.Counts["discards"])
}

func TestPendingImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	legacy := pendingfix.PendingLegacyHome(t.TempDir())
	written := pendingfix.NewRecordedPending()
	written.FailOnce = true

	err := pendingfix.RunPending(t, h, legacy, written)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, pendingfix.ErrOperationRefused.Error())

	require.NoError(t, pendingfix.RunPending(t, h, legacy, written))

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Len(t, written.Operations, 3)
}

func TestPendingImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	written := pendingfix.NewRecordedPending()
	impl := pending.Impl(
		spacefix.SnapshotSource{Home: pendingfix.PendingLegacyHome(t.TempDir())},
		folderfix.RecordedChats{Err: errChats},
		written,
		pendingfix.FixedClock{},
	)

	_, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.ErrorIs(t, err, errChats)
	assert.Empty(t, written.Puts)
}

func TestPendingImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := pendingfix.NewRecordedPending()
	impl := pending.Impl(
		spacefix.SnapshotSource{Home: pendingfix.PendingLegacyHome(t.TempDir())},
		folderfix.RecordedChats{},
		written,
		pendingfix.FixedClock{},
	)

	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
}
