package adapter_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type gormTx struct {
	db *gorm.DB
}

func (g gormTx) Native() any { return g.db }

type ownerCase struct {
	owner       adapter.Owner
	file        string
	eventSource bool
}

func ownerCases() []ownerCase {
	return []ownerCase{
		{owner: adapter.Space, file: "space.db"},
		{owner: adapter.Folder, file: "folder.db", eventSource: true},
		{owner: adapter.Client, file: "client.db"},
		{owner: adapter.Setting, file: "setting.db"},
		{owner: adapter.Operation, file: "operation.db"},
		{owner: adapter.Agents, file: "agents.db", eventSource: true},
		{owner: adapter.Terminal, file: "terminal.db"},
		{owner: adapter.Extension, file: "extension.db"},
		{owner: adapter.Bus, file: "bus.db"},
	}
}

func openAt(
	t *testing.T,
	root string,
	opts ...adapter.Option,
) adapter.Container {
	t.Helper()
	c, err := adapter.New(append([]adapter.Option{adapter.WithHomeDir(root)}, opts...)...)
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestNew_OpensEveryOwnersDatabase(t *testing.T) {
	root := t.TempDir()
	c := openAt(t, root)

	for _, tc := range ownerCases() {
		t.Run(tc.file, func(t *testing.T) {
			info, err := os.Stat(filepath.Join(root, "state", "store", tc.file))
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
			assert.NotNil(t, c.Store(tc.owner))
		})
	}
}

func TestOutbox_EachOwnerHasItsOwnTable(t *testing.T) {
	c := openAt(t, t.TempDir())

	for _, tc := range ownerCases() {
		t.Run(tc.file, func(t *testing.T) {
			ctx := context.Background()
			fact := []byte(tc.file)
			require.NoError(t, outbox.Append(ctx, gormTx{db: c.Store(tc.owner)}, fact))

			got, err := c.Outbox(tc.owner).ReadFrom(ctx, 0, 10)

			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, fact, got[0].Fact)
		})
	}
}

func TestOutbox_RollsBackWithTheOwnersTransaction(t *testing.T) {
	c := openAt(t, t.TempDir())
	ctx := context.Background()

	err := c.Store(adapter.Space).Transaction(func(tx *gorm.DB) error {
		if err := outbox.Append(ctx, gormTx{db: tx}, []byte("lost")); err != nil {
			return err
		}
		return assert.AnError
	})

	require.ErrorIs(t, err, assert.AnError)
	got, err := c.Outbox(adapter.Space).ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestNew_CommitHookReportsEachCommittedOutboxFact(t *testing.T) {
	var seen []string
	c := openAt(t, t.TempDir(), adapter.WithCommitHook(func(fact string) { seen = append(seen, fact) }))
	ctx := context.Background()

	rolledBack := c.Store(adapter.Space).Transaction(func(tx *gorm.DB) error {
		require.NoError(t, outbox.Append(ctx, gormTx{db: tx}, []byte(`{"name":"lost"}`)))
		return assert.AnError
	})
	committed := c.Store(adapter.Folder).Transaction(func(tx *gorm.DB) error {
		return outbox.Append(ctx, gormTx{db: tx}, []byte(`{"name":"folder.created"}`))
	})

	require.ErrorIs(t, rolledBack, assert.AnError)
	require.NoError(t, committed)
	assert.Equal(t, []string{"folder.created"}, seen)
}

func TestEventStore_OnlyEventSourcedOwnersHaveOne(t *testing.T) {
	c := openAt(t, t.TempDir())

	for _, tc := range ownerCases() {
		t.Run(tc.file, func(t *testing.T) {
			_, hasEvents := c.EventStore(tc.owner)
			_, hasSnapshots := c.SnapshotStore(tc.owner)

			assert.Equal(t, tc.eventSource, hasEvents)
			assert.Equal(t, tc.eventSource, hasSnapshots)
		})
	}
}

func TestEventStore_AgentsShareTheirFileWithTheOutbox(t *testing.T) {
	c := openAt(t, t.TempDir())
	ctx := context.Background()
	events, ok := c.EventStore(adapter.Agents)
	require.True(t, ok)

	_, err := events.ReadFrom(ctx, "missing", 0)

	require.NoError(t, err)
	got, err := c.Outbox(adapter.Agents).ReadFrom(ctx, 0, 1)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestLog_HoldsFactsInTheBusFile(t *testing.T) {
	c := openAt(t, t.TempDir())
	ctx := context.Background()
	fact := journal.LogFact{Source: "space", Seq: 1, ID: "a", Name: "space.opened", Payload: []byte("{}"), Created: time.Unix(1, 0)}

	require.NoError(t, c.Log().Append(ctx, fact))

	got, err := c.Log().ReadFrom(ctx, "space", 0, 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "space.opened", got[0].Name)
}

func TestBlobs_StoreContentUnderTheHome(t *testing.T) {
	c := openAt(t, t.TempDir())

	ref, err := c.Blobs().Put([]byte("payload"))

	require.NoError(t, err)
	got, err := c.Blobs().Get(ref)
	require.NoError(t, err)
	assert.Equal(t, []byte("payload"), got)
}

func TestClose_ReleasesEveryDatabase(t *testing.T) {
	root := t.TempDir()
	c, err := adapter.New(adapter.WithHomeDir(root))
	require.NoError(t, err)
	sqlDB, err := c.Store(adapter.Space).DB()
	require.NoError(t, err)

	require.NoError(t, c.Close())

	require.Error(t, sqlDB.Ping())
	require.NoError(t, c.Close(), "a second Close is a no-op")
	again := openAt(t, root)
	assert.NotNil(t, again.Store(adapter.Space))
}

func TestNew_OpensAHomeItsMigrationSessionHolds(t *testing.T) {
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	c, err := adapter.New(adapter.WithHomeDir(h.Root()))
	require.NoError(t, err)
	require.NoError(t, c.Close())
}

func TestNew_DefaultDirs_UsesHome(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv(home.EnvVar, "")
	c, err := adapter.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	assert.Equal(t, filepath.Join(userHome, ".crowbar"), c.Home().Root())
}

func TestNew_DoesNotUseEnvHomeWhenOneIsGiven(t *testing.T) {
	envHome := t.TempDir()
	t.Setenv("CROWBAR_HOME", envHome)
	root := t.TempDir()
	openAt(t, root)

	_, err := os.Stat(filepath.Join(root, "state", "store", "space.db"))
	require.NoError(t, err)
	_, statErr := os.Stat(filepath.Join(envHome, "state", "store", "space.db"))
	assert.True(t, os.IsNotExist(statErr))
}

func TestNew_CreatesAnOwnerOnlyHomeRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	c := openAt(t, root)

	for _, dir := range []string{root, c.Home().State(), c.Home().Events(), c.Home().Store(), c.Home().Content()} {
		info, err := os.Stat(dir)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), dir)
	}
}

func TestNew_NarrowsTheStateDirsAnOlderBuildLeftOpen(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	h, err := home.ResolveDir(root)
	require.NoError(t, err)
	for _, dir := range []string{h.Events(), h.Store()} {
		require.NoError(t, os.MkdirAll(dir, 0o750))
		require.NoError(t, os.Chmod(dir, 0o750))
	}
	require.NoError(t, os.Chmod(h.State(), 0o750))
	openAt(t, root)

	for _, dir := range []string{h.State(), h.Events(), h.Store()} {
		info, err := os.Stat(dir)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), dir)
	}
}

func TestNew_LeavesTheModeOfAnExistingHomeRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "home")
	require.NoError(t, os.Mkdir(root, 0o700))
	require.NoError(t, os.Chmod(root, 0o711))
	openAt(t, root)

	info, err := os.Stat(root)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o711), info.Mode().Perm())
}

func TestNew_RejectsARelativeHome(t *testing.T) {
	_, err := adapter.New(adapter.WithHomeDir("relative/home"))
	require.ErrorContains(t, err, "must be an absolute path")
}

func TestLedger_StampsWritesWithTheInjectedClockAndPurgesByIt(t *testing.T) {
	root := t.TempDir()
	at := time.Unix(1_700_000_000, 0)
	reopenAt := func(now time.Time) adapter.Container {
		return openAt(t, root, adapter.WithClock(func() time.Time { return now }))
	}
	first := reopenAt(at)
	require.NoError(t, first.Ledger().DeadLetter(t.Context(), ledgerstore.DeadLetter{Reason: "unknown_runner"}))
	require.NoError(t, first.Close())

	tests := []struct {
		name  string
		now   time.Time
		count int
	}{
		{name: "within retention", now: at.Add(time.Hour), count: 1},
		{name: "past retention", now: at.Add(31 * 24 * time.Hour), count: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := reopenAt(tc.now)

			n, err := c.Ledger().DeadLetterCount(t.Context(), "unknown_runner")

			require.NoError(t, err)
			assert.Equal(t, tc.count, n)
			assert.NoError(t, c.Close())
		})
	}
}
