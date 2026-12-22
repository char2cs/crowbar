package migration_test

import (
	"context"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"
	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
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
	require.NoError(t, os.MkdirAll(h.Store(), location.StoreDirMode))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), legacyhome.WorkspaceDBFile))
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","repoId":"r1","branch":"main","lockOverride":true}')`,
	).Error)
	require.NoError(t, location.Close(db))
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
	impl := migration.Impls(migration.ImplArgs{Handoff: store})[catalog.HandOff]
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
	require.NoError(t, os.MkdirAll(h.Store(), location.StoreDirMode))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), legacyhome.WorkspaceDBFile))
	require.NoError(t, err)
	require.NoError(t, db.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","repoId":"r1","branch":"a","worktreePath":"/wt/a","lockOverride":true}');`+
			`INSERT INTO read_workspaces VALUES ('w2', '{"id":"w2","repoId":"r1","branch":"b","worktreePath":"/wt/b","mergeStrategy":"squash"}')`,
	).Error)
	require.NoError(t, location.Close(db))
	handofffix.WriteViewed(t, h, `{"w1":{"a.go":"s"}}`)
	WriteLogAt(t, filepath.Join(h.Events(), "agent_chat.db"), map[string][]ChatDoc{"c1": {{ID: "c1", Workspace: "w1"}}})
	ledgerPath := filepath.Join(h.Store(), ledgerstore.FileName)
	WriteLedgerRows(t, ledgerPath, handoffscanfix.MoveRow(t, "feat", "abc", "elsewhere"))
	WithDB(t, ledgerPath, func(db *gormdb.DB) {
		require.NoError(t, db.Exec("UPDATE chat_ledger SET body = ?", handoffscanfix.MoveRow(t, "feat", "abc", "").Body).Error)
	})
}

func TestHandoffStep_ACrashAfterTheSplitStillHandsEverythingOff(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeSplitHandoffLegacy(t, h)
	RunSplit(t, h)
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
	RunSplit(t, h)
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

type ChatDoc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
	Working   bool   `json:"working"`
	Ledger    int    `json:"ledgerCursor"`
}

func WriteLog[T any](
	t *testing.T,
	histories map[string][]T,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "events.db")
	WriteLogAt(t, path, histories)
	return path
}

func WriteLogAt[T any](
	t *testing.T,
	path string,
	histories map[string][]T,
) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	log, err := eventsqlite.NewEventStore(path)
	require.NoError(t, err)
	ax, err := asynx.New[T]().WithEventStore(log).WithSnapshotStore(asynxstore.NewSnapshots()).
		WithSchemaVersion(1).Build()
	require.NoError(t, err)
	for id, history := range histories {
		for _, doc := range history {
			_, err = ax.SendWait(ctx, write[T]{id: id, doc: doc})
			require.NoError(t, err)
		}
	}
	require.NoError(t, ax.Shutdown(ctx))
	closer, ok := log.(io.Closer)
	require.True(t, ok)
	require.NoError(t, closer.Close())
}

type write[T any] struct {
	id  string
	doc T
}

func (w write[T]) AggregateID() string { return w.id }

func (w write[T]) EventName() string { return "legacy.written" }

func (w write[T]) ShouldSnapshot() bool { return false }

func (w write[T]) Validate(*T) error { return nil }

func (w write[T]) EmitEvent(*T) T { return w.doc }

func WriteLedgerRows(
	t *testing.T,
	path string,
	rows ...ledgerrow.Row,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	store, err := ledgerstore.Open(t.Context(), db, time.Now)
	require.NoError(t, err)
	for _, row := range rows {
		_, _, err = store.Append(t.Context(), "c1", row)
		require.NoError(t, err)
	}
	require.NoError(t, location.Close(db))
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
