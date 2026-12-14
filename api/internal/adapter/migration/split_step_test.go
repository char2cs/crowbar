package migration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func withDB(
	t *testing.T,
	path string,
	fn func(db *gormdb.DB),
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	fn(db)
	require.NoError(t, closeGorm(db, path))
}

func seedLegacy(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	withDB(t, filepath.Join(h.State(), viewDBFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(
			&legacyProject{}, &legacyClient{}, &legacyOperation{}, &legacyTerminalProfile{},
			&legacyTerminalSession{}, &legacyAgentProviderPreference{}, &legacyRepository{},
		))
		require.NoError(t, db.Create([]legacyProject{{ID: "p1", Name: "one"}, {ID: "p2", Name: "two"}}).Error)
		require.NoError(t, db.Create(&legacyClient{ID: "c1", TokenHash: "h1"}).Error)
		require.NoError(t, db.Create(&legacyTerminalSession{SessionID: "s1", ChatID: "chat"}).Error)
		require.NoError(t, db.Create(&legacyAgentProviderPreference{ProviderID: "claude", Priority: 2}).Error)
		require.NoError(t, db.Create(&legacyRepository{ID: "r1", ProjectID: "p1"}).Error)
		require.NoError(t, db.Exec("CREATE TABLE unrelated (id TEXT PRIMARY KEY)").Error)
	})
	withDB(t, filepath.Join(h.Events(), "agent_chat.db"), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE events (aggregate_id TEXT, version INTEGER, data BLOB, PRIMARY KEY (aggregate_id, version))").Error)
		require.NoError(t, db.Exec("INSERT INTO events VALUES ('a', 1, x'01'), ('a', 2, x'02')").Error)
	})
	withDB(t, filepath.Join(h.Store(), "chat_ledger.db"), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE chat_ledger (chat_id TEXT, seq INTEGER, PRIMARY KEY (chat_id, seq))").Error)
		require.NoError(t, db.Exec("INSERT INTO chat_ledger VALUES ('c', 1), ('c', 2), ('c', 3)").Error)
		require.NoError(t, db.Exec("CREATE TABLE outbox (seq INTEGER PRIMARY KEY, fact BLOB)").Error)
		require.NoError(t, db.Exec("INSERT INTO outbox VALUES (1, x'00')").Error)
	})
}

func runSplit(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	cat, err := migrate.NewCatalog(
		migrate.Step{Number: StepLedgerLayout, Name: "ledger-layout", Phase: migrate.PreOpen, From: 0, To: legacyLayout, Plan: planLedgerLayout},
		migrate.Step{Number: StepSplitViewDB, Name: "split-view-db", Phase: migrate.PreOpen, From: legacyLayout, To: legacyLayout, Plan: PlanSplit},
	)
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	require.NoError(t, sess.RunPreOpen(context.Background(), migrate.Impls{StepLedgerLayout: {Apply: recordLayout}, StepSplitViewDB: SplitImpl()}))
	require.NoError(t, sess.Close())
}

func rowCount(
	t *testing.T,
	h home.Home,
	file string,
	table string,
) (
	rows int64,
	present bool,
) {
	t.Helper()
	withDB(t, filepath.Join(h.Store(), file), func(db *gormdb.DB) {
		present = db.Migrator().HasTable(table)
		if present {
			require.NoError(t, db.Table(table).Count(&rows).Error)
		}
	})
	return rows, present
}

func TestSplit_RoutesEveryTableToItsOwnerAndKeepsWhatHandOffStillReads(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)

	runSplit(t, h)

	tests := []struct {
		name  string
		file  string
		table string
		rows  int64
		there bool
	}{
		{"projects", spaceFile, "projects", 2, true},
		{"clients", clientFile, "clients", 1, true},
		{"operations reach their owner through its importer", operationFile, "operations", 0, false},
		{"terminal profiles", terminalFile, "terminal_profiles", 0, true},
		{"terminal sessions reach their owner through its importer", terminalFile, "terminal_sessions", 0, false},
		{"provider preferences", agentsFile, "agent_provider_preferences", 1, true},
		{"agent events are rebuilt by the threads step", agentsFile, "events", 0, false},
		{"chat ledger", agentsFile, "chat_ledger", 3, true},
		{"the old outbox is not carried", agentsFile, "outbox", 0, false},
		{"repositories stay for the hand-off", spaceFile, "repositories", 0, false},
		{"unrouted view tables stay behind", spaceFile, "unrelated", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, present := rowCount(t, h, tt.file, tt.table)
			assert.Equal(t, tt.there, present)
			assert.Equal(t, tt.rows, rows)
		})
	}
	for _, rel := range releasedSources() {
		assert.NoFileExists(t, sourcePath(h, rel))
	}
	assert.FileExists(t, sourcePath(h, "state/"+viewDBFile))
	assert.FileExists(t, sourcePath(h, "state/events/agent_chat.db"))
}

func TestSplit_IsIdempotentAndKeepsRowsAlreadyInTheTarget(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	withDB(t, filepath.Join(h.Store(), spaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&legacyProject{}))
		require.NoError(t, db.Create([]legacyProject{{ID: "p1", Name: "one"}, {ID: "p9", Name: "kept"}}).Error)
	})

	runSplit(t, h)
	runSplit(t, h)

	rows, _ := rowCount(t, h, spaceFile, "projects")
	assert.EqualValues(t, 3, rows)
	assert.Len(t, migratetest.Applied(t, h)[StepSplitViewDB], 1)
}

func TestSplit_LeavesATableItsOwnerAlreadyCreatedWithAnotherShape(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	withDB(t, filepath.Join(h.Store(), terminalFile), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE terminal_profiles (id TEXT PRIMARY KEY, label TEXT)").Error)
	})

	runSplit(t, h)

	rows, present := rowCount(t, h, terminalFile, "terminal_profiles")
	assert.True(t, present)
	assert.Zero(t, rows)
	withDB(t, filepath.Join(h.Store(), terminalFile), func(db *gormdb.DB) {
		assert.False(t, db.Migrator().HasColumn("terminal_profiles", "name"))
	})
}

func TestPlanSplit_IsEmptyWithoutSources(t *testing.T) {
	h := testutil.FixtureHome(t)

	plan, err := PlanSplit(context.Background(), migrate.Env{Home: h})

	require.NoError(t, err)
	assert.True(t, plan.Empty())
}

func TestPlanSplit_NamesTheConversionAndTheRemoval(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)

	plan, err := PlanSplit(context.Background(), migrate.Env{Home: h})

	require.NoError(t, err)
	require.Len(t, plan.Actions, 2)
	assert.EqualValues(t, 1, plan.Actions[1].Count)
	assert.True(t, plan.RewritesState)
}
