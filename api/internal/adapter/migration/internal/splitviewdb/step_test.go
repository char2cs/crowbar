package splitviewdb_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb/model"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func seedLegacy(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	WithDB(t, filepath.Join(h.State(), location.ViewFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(
			&legacy.Project{}, &model.Client{}, &operation.Operation{}, &model.TerminalProfile{},
			&terminal.Session{}, &model.AgentProviderPreference{}, &legacy.Repository{},
		))
		require.NoError(t, db.Create([]legacy.Project{{ID: "p1", Name: "one"}, {ID: "p2", Name: "two"}}).Error)
		require.NoError(t, db.Create(&model.Client{ID: "c1", TokenHash: "h1"}).Error)
		require.NoError(t, db.Create(&terminal.Session{SessionID: "s1", ChatID: "chat"}).Error)
		require.NoError(t, db.Create(&model.AgentProviderPreference{ProviderID: "claude", Priority: 2}).Error)
		require.NoError(t, db.Create(&legacy.Repository{ID: "r1", ProjectID: "p1"}).Error)
		require.NoError(t, db.Exec("CREATE TABLE unrelated (id TEXT PRIMARY KEY)").Error)
	})
	WithDB(t, filepath.Join(h.Events(), "agent_chat.db"), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE events (aggregate_id TEXT, version INTEGER, data BLOB, PRIMARY KEY (aggregate_id, version))").Error)
		require.NoError(t, db.Exec("INSERT INTO events VALUES ('a', 1, x'01'), ('a', 2, x'02')").Error)
	})
	WithDB(t, filepath.Join(h.Store(), "chat_ledger.db"), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE chat_ledger (chat_id TEXT, seq INTEGER, PRIMARY KEY (chat_id, seq))").Error)
		require.NoError(t, db.Exec("INSERT INTO chat_ledger VALUES ('c', 1), ('c', 2), ('c', 3)").Error)
		require.NoError(t, db.Exec("CREATE TABLE outbox (seq INTEGER PRIMARY KEY, fact BLOB)").Error)
		require.NoError(t, db.Exec("INSERT INTO outbox VALUES (1, x'00')").Error)
	})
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
	WithDB(t, filepath.Join(h.Store(), file), func(db *gormdb.DB) {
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

	RunSplit(t, h)

	tests := []struct {
		name  string
		file  string
		table string
		rows  int64
		there bool
	}{
		{"projects", location.SpaceFile, "projects", 2, true},
		{"clients", location.ClientFile, "clients", 1, true},
		{"operations reach their owner through its importer", location.OperationFile, "operations", 0, false},
		{"terminal profiles", location.TerminalFile, "terminal_profiles", 0, true},
		{"terminal sessions reach their owner through its importer", location.TerminalFile, "terminal_sessions", 0, false},
		{"provider preferences", location.AgentsFile, "agent_provider_preferences", 1, true},
		{"agent events are rebuilt by the threads step", location.AgentsFile, "events", 0, false},
		{"chat ledger", location.AgentsFile, "chat_ledger", 3, true},
		{"the old outbox is not carried", location.AgentsFile, "outbox", 0, false},
		{"repositories stay for the hand-off", location.SpaceFile, "repositories", 0, false},
		{"unrouted view tables stay behind", location.SpaceFile, "unrelated", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, present := rowCount(t, h, tt.file, tt.table)
			assert.Equal(t, tt.there, present)
			assert.Equal(t, tt.rows, rows)
		})
	}
	for _, rel := range location.ReleasedSources() {
		assert.NoFileExists(t, location.Source(h, rel))
	}
	assert.FileExists(t, location.Source(h, "state/"+location.ViewFile))
	assert.FileExists(t, location.Source(h, "state/events/agent_chat.db"))
}

func TestSplit_IsIdempotentAndKeepsRowsAlreadyInTheTarget(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	WithDB(t, filepath.Join(h.Store(), location.SpaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&legacy.Project{}))
		require.NoError(t, db.Create([]legacy.Project{{ID: "p1", Name: "one"}, {ID: "p9", Name: "kept"}}).Error)
	})

	RunSplit(t, h)
	RunSplit(t, h)

	rows, _ := rowCount(t, h, location.SpaceFile, "projects")
	assert.EqualValues(t, 3, rows)
	assert.Len(t, migratetest.Applied(t, h)[catalog.SplitViewDB], 1)
}

func TestSplit_LeavesATableItsOwnerAlreadyCreatedWithAnotherShape(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	WithDB(t, filepath.Join(h.Store(), location.TerminalFile), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE terminal_profiles (id TEXT PRIMARY KEY, label TEXT)").Error)
	})

	RunSplit(t, h)

	rows, present := rowCount(t, h, location.TerminalFile, "terminal_profiles")
	assert.True(t, present)
	assert.Zero(t, rows)
	WithDB(t, filepath.Join(h.Store(), location.TerminalFile), func(db *gormdb.DB) {
		assert.False(t, db.Migrator().HasColumn("terminal_profiles", "name"))
	})
}

func TestSplit_CarriesRowsIntoATableItsOwnerCreatedWithOneMoreColumn(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	WithDB(t, filepath.Join(h.Store(), location.ClientFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&model.Client{}))
		require.NoError(t, db.Exec("ALTER TABLE clients ADD COLUMN replaces TEXT").Error)
	})

	RunSplit(t, h)

	WithDB(t, filepath.Join(h.Store(), location.ClientFile), func(db *gormdb.DB) {
		var hashes []string
		require.NoError(t, db.Table("clients").Where("replaces IS NULL").Pluck("token_hash", &hashes).Error)
		assert.Equal(t, []string{"h1"}, hashes)
	})
}

func TestPlanSplit_IsEmptyWithoutSources(t *testing.T) {
	h := testutil.FixtureHome(t)

	plan, err := splitviewdb.Plan(context.Background(), migratestep.Env{Home: h})

	require.NoError(t, err)
	assert.True(t, plan.Empty())
}

func TestPlanSplit_NamesTheConversionAndTheRemoval(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)

	plan, err := splitviewdb.Plan(context.Background(), migratestep.Env{Home: h})

	require.NoError(t, err)
	require.Len(t, plan.Actions, 2)
	assert.EqualValues(t, 1, plan.Actions[1].Count)
	assert.True(t, plan.RewritesState)
}

func WithDB(
	t *testing.T,
	path string,
	fn func(db *gormdb.DB),
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	fn(db)
	require.NoError(t, location.CloseGorm(db, path))
}

func RunSplit(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	cat, err := migrate.NewCatalog(
		migratestep.Step{Number: catalog.LedgerLayout, Name: "ledger-layout", Phase: migratestep.PreOpen, From: 0, To: catalog.LegacyLayout, Plan: catalog.PlanLedgerLayout},
		migratestep.Step{Number: catalog.SplitViewDB, Name: "split-view-db", Phase: migratestep.PreOpen, From: catalog.LegacyLayout, To: catalog.LegacyLayout, Plan: splitviewdb.Plan},
	)
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	require.NoError(t, sess.RunPreOpen(context.Background(), apply.Routines{catalog.LedgerLayout: {Apply: catalog.RecordLayout}, catalog.SplitViewDB: splitviewdb.Impl()}))
	require.NoError(t, sess.Close())
}
