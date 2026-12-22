package migration_test

import (
	"context"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/placementsfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/sourcefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/splitfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

type recordedHandoff struct {
	keys    []string
	records map[string]string
}

func (r *recordedHandoff) Put(
	_ context.Context,
	key string,
	value []byte,
) error {
	r.keys = append(r.keys, key)
	if r.records == nil {
		r.records = map[string]string{}
	}
	r.records[key] = string(value)
	return nil
}

func writeHandedOffLegacy(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	fixture.ExecViewDB(t, h, "CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
		"INSERT INTO repositories (id, project_id, name, path) VALUES ('r1','p1','Repo','/repo')")
	require.NoError(t, os.MkdirAll(h.Store(), place.StoreDirMode))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), source.WorkspaceDBFile))
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","repoId":"r1","branch":"main","lockOverride":true}')`,
	).Error)
	require.NoError(t, viewdb.Close(db))
}

func applyHandoff(
	t *testing.T,
	h home.Home,
	store *recordedHandoff,
) (
	migratetally.Counts,
	error,
) {
	t.Helper()
	impl := migration.Impls(migration.ImplArgs{Handoff: store})[step.HandOff]
	return impl.Apply(t.Context(), migratestep.Env{Home: h, Log: slog.Default()}, nil)
}

func TestHandoffStep_AHomeWithoutALegacyStoreHandsNothingOff(t *testing.T) {
	h := testutil.FixtureHome(t)
	store := &recordedHandoff{}

	counts, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, store.keys)
}

func TestHandoffStep_HandsTheLockOverrideOfTheLegacyStoreToGit(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeHandedOffLegacy(t, h)
	store := &recordedHandoff{}

	counts, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.Equal(t, []string{handoffrecord.LockPrefix + "repo:/repo/branch:main"}, store.keys)
	assert.Equal(t, int64(1), counts[handoffrecord.Locks])
}

func writeSplitHandoffLegacy(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	fixture.ExecViewDB(t, h, "CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
		"INSERT INTO repositories (id, project_id, name, path) VALUES ('r1','p1','Repo','/repo')")
	require.NoError(t, os.MkdirAll(h.Store(), place.StoreDirMode))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), source.WorkspaceDBFile))
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","repoId":"r1","branch":"a","worktreePath":"/wt/a","lockOverride":true}');`+
			`INSERT INTO read_workspaces VALUES ('w2', '{"id":"w2","repoId":"r1","branch":"b","worktreePath":"/wt/b","mergeStrategy":"squash"}')`,
	).Error)
	require.NoError(t, viewdb.Close(db))
	handofffix.WriteViewed(t, h, `{"w1":{"a.go":"s"}}`)
	placementsfix.WriteLogAt(t, filepath.Join(h.Events(), "agent_chat.db"), map[string][]placementsfix.ChatDoc{"c1": {{ID: "c1", Workspace: "w1"}}})
	ledgerPath := filepath.Join(h.Store(), ledgerstore.FileName)
	sourcefix.WriteLedgerRows(t, ledgerPath, handoffscanfix.MoveRow(t, "feat", "abc", "elsewhere"))
	splitfix.WithDB(t, ledgerPath, func(db *gormdb.DB) {
		require.NoError(t, db.Exec("UPDATE chat_ledger SET body = ?", handoffscanfix.MoveRow(t, "feat", "abc", "").Body).Error)
	})
}

func TestHandoffStep_ACrashAfterTheSplitStillHandsEverythingOff(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeSplitHandoffLegacy(t, h)
	splitfix.RunSplit(t, h)
	store := &recordedHandoff{}

	counts, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		handoffrecord.LockPrefix + "repo:/repo/wt:/wt/a",
		handoffrecord.LockPrefix + "repo:/repo/wt:/wt/b",
		handoffrecord.ReviewPrefix + "repo:/repo/wt:/wt/a",
		handoffrecord.MovePrefix + "repo:/repo/wt:/wt/a/c1",
	}, store.keys)
	assert.JSONEq(t, `{"lockOverride":true}`, store.records[handoffrecord.LockPrefix+"repo:/repo/wt:/wt/a"])
	assert.JSONEq(t, `{"mergeStrategy":"squash"}`, store.records[handoffrecord.LockPrefix+"repo:/repo/wt:/wt/b"])
	assert.JSONEq(t, `{"threadId":"c1","branch":"feat","base":"abc"}`, store.records[handoffrecord.MovePrefix+"repo:/repo/wt:/wt/a/c1"])
	assert.Equal(t, migratetally.Counts{"lock-overrides": 1, "merge-strategies": 1, "viewed-marks": 1, "pending-moves": 1}, counts)
}

func TestHandoffStep_ARerunAfterTheSplitWritesTheSameRecordsOnce(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeSplitHandoffLegacy(t, h)
	splitfix.RunSplit(t, h)
	store := &recordedHandoff{}
	first, err := applyHandoff(t, h, store)
	require.NoError(t, err)
	written := maps.Clone(store.records)

	again, err := applyHandoff(t, h, store)

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Equal(t, written, store.records)
	assert.Len(t, store.keys, 2*len(written))
}
