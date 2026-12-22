package split_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/splitfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyoperation"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/model"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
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
	splitfix.WithDB(t, filepath.Join(h.State(), viewdb.File), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(
			&workspace.Project{}, &model.Client{}, &legacyoperation.Operation{}, &model.TerminalProfile{},
			&terminal.Session{}, &model.AgentProviderPreference{}, &workspace.Repository{},
		))
		require.NoError(t, db.Create([]workspace.Project{{ID: "p1", Name: "one"}, {ID: "p2", Name: "two"}}).Error)
		require.NoError(t, db.Create(&model.Client{ID: "c1", TokenHash: "h1"}).Error)
		require.NoError(t, db.Create(&terminal.Session{SessionID: "s1", ChatID: "chat"}).Error)
		require.NoError(t, db.Create(&model.AgentProviderPreference{ProviderID: "claude", Priority: 2}).Error)
		require.NoError(t, db.Create(&workspace.Repository{ID: "r1", ProjectID: "p1"}).Error)
		require.NoError(t, db.Exec("CREATE TABLE unrelated (id TEXT PRIMARY KEY)").Error)
	})
	splitfix.WithDB(t, filepath.Join(h.Events(), "agent_chat.db"), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE events (aggregate_id TEXT, version INTEGER, data BLOB, PRIMARY KEY (aggregate_id, version))").Error)
		require.NoError(t, db.Exec("INSERT INTO events VALUES ('a', 1, x'01'), ('a', 2, x'02')").Error)
	})
	splitfix.WithDB(t, filepath.Join(h.Store(), "chat_ledger.db"), func(db *gormdb.DB) {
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
	splitfix.WithDB(t, filepath.Join(h.Store(), file), func(db *gormdb.DB) {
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

	splitfix.RunSplit(t, h)

	tests := []struct {
		name  string
		file  string
		table string
		rows  int64
		there bool
	}{
		{"projects", place.SpaceFile, "projects", 2, true},
		{"clients", place.ClientFile, "clients", 1, true},
		{"operations reach their owner through its importer", place.OperationFile, "operations", 0, false},
		{"terminal profiles", place.TerminalFile, "terminal_profiles", 0, true},
		{"terminal sessions reach their owner through its importer", place.TerminalFile, "terminal_sessions", 0, false},
		{"provider preferences", place.AgentsFile, "agent_provider_preferences", 1, true},
		{"agent events are rebuilt by the threads step", place.AgentsFile, "events", 0, false},
		{"chat ledger", place.AgentsFile, "chat_ledger", 3, true},
		{"the old outbox is not carried", place.AgentsFile, "outbox", 0, false},
		{"repositories stay for the hand-off", place.SpaceFile, "repositories", 0, false},
		{"unrouted view tables stay behind", place.SpaceFile, "unrelated", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, present := rowCount(t, h, tt.file, tt.table)
			assert.Equal(t, tt.there, present)
			assert.Equal(t, tt.rows, rows)
		})
	}
	for _, rel := range place.ReleasedSources() {
		assert.NoFileExists(t, place.Source(h, rel))
	}
	assert.FileExists(t, place.Source(h, "state/"+viewdb.File))
	assert.FileExists(t, place.Source(h, "state/events/agent_chat.db"))
}

func TestSplit_IsIdempotentAndKeepsRowsAlreadyInTheTarget(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	splitfix.WithDB(t, filepath.Join(h.Store(), place.SpaceFile), func(db *gormdb.DB) {
		require.NoError(t, db.AutoMigrate(&workspace.Project{}))
		require.NoError(t, db.Create([]workspace.Project{{ID: "p1", Name: "one"}, {ID: "p9", Name: "kept"}}).Error)
	})

	splitfix.RunSplit(t, h)
	splitfix.RunSplit(t, h)

	rows, _ := rowCount(t, h, place.SpaceFile, "projects")
	assert.EqualValues(t, 3, rows)
	assert.Len(t, migratetest.Applied(t, h)[step.SplitViewDB], 1)
}

func TestSplit_LeavesATableItsOwnerAlreadyCreatedWithAnotherShape(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)
	splitfix.WithDB(t, filepath.Join(h.Store(), place.TerminalFile), func(db *gormdb.DB) {
		require.NoError(t, db.Exec("CREATE TABLE terminal_profiles (id TEXT PRIMARY KEY, label TEXT)").Error)
	})

	splitfix.RunSplit(t, h)

	rows, present := rowCount(t, h, place.TerminalFile, "terminal_profiles")
	assert.True(t, present)
	assert.Zero(t, rows)
	splitfix.WithDB(t, filepath.Join(h.Store(), place.TerminalFile), func(db *gormdb.DB) {
		assert.False(t, db.Migrator().HasColumn("terminal_profiles", "name"))
	})
}

func TestPlanSplit_IsEmptyWithoutSources(t *testing.T) {
	h := testutil.FixtureHome(t)

	plan, err := split.Plan(context.Background(), migratestep.Env{Home: h})

	require.NoError(t, err)
	assert.True(t, plan.Empty())
}

func TestPlanSplit_NamesTheConversionAndTheRemoval(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)

	plan, err := split.Plan(context.Background(), migratestep.Env{Home: h})

	require.NoError(t, err)
	require.Len(t, plan.Actions, 2)
	assert.EqualValues(t, 1, plan.Actions[1].Count)
	assert.True(t, plan.RewritesState)
}
