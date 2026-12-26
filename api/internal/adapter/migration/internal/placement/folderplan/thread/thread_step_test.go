package thread_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestThreadsImpl_CountsWhatItWroteAndWhatItSkipped(t *testing.T) {
	h := testutil.FixtureHome(t)
	WriteThreads(t, h, threadcorpus.NewThreadsCorpus(t, h))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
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
	corpus := threadcorpus.NewThreadsCorpus(t, h)
	written := threadcorpus.NewRecordedThreads()
	written.FailAt, written.FailOnce = "c3", true

	err := RunThreads(t, h, corpus.Home, corpus.Chats, written)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, threadcorpus.ErrThreadRefused.Error())
	first := len(written.Puts)

	require.NoError(t, RunThreads(t, h, corpus.Home, corpus.Chats, written))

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
	corpus := threadcorpus.NewThreadsCorpus(t, h)
	written := threadcorpus.NewRecordedThreads()

	err := RunThreads(t, h, corpus.Home, foldercorpus.RecordedChats{Err: errChats}, written)

	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errChats.Error())
	assert.Empty(t, written.Puts)
}

func TestThreadsImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := threadcorpus.NewThreadsCorpus(t, h)
	written := threadcorpus.NewRecordedThreads()
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := thread.Impl(spacecorpus.SnapshotSource{Home: corpus.Home}, corpus.Chats, written)
	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
}
