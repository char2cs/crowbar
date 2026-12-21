package thread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadsImpl_CountsWhatItWroteAndWhatItSkipped(t *testing.T) {
	h := testutil.FixtureHome(t)
	threadfix.WriteThreads(t, h, threadfix.NewThreadsCorpus(t, h))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, setting.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migratetally.Counts{
		"threads":          11,
		"placements":       11,
		"rehung":           1,
		"tombstoned_chats": 1,
		"unplaced_chats":   1,
	}, report.Last.Counts)
}

func TestThreadsImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	written := threadfix.NewRecordedThreads()
	written.FailAt, written.FailOnce = "c3", true

	err := threadfix.RunThreads(t, h, corpus.Home, corpus.Chats, written)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, threadfix.ErrThreadRefused.Error())
	first := len(written.Puts)

	require.NoError(t, threadfix.RunThreads(t, h, corpus.Home, corpus.Chats, written))

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.Puts), first)
	assert.Contains(t, written.Threads, domainthread.ID("c3"))
	assert.Equal(t, 2, written.Closed)
}

func TestThreadsImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	written := threadfix.NewRecordedThreads()

	err := threadfix.RunThreads(t, h, corpus.Home, folderfix.RecordedChats{Err: errChats}, written)

	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errChats.Error())
	assert.Empty(t, written.Puts)
}

func TestThreadsImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadfix.NewThreadsCorpus(t, h)
	written := threadfix.NewRecordedThreads()
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := thread.Impl(spacefix.SnapshotSource{Home: corpus.Home}, corpus.Chats, written)
	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
}
