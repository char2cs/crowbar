package migration_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/migration/destination"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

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
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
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
	viewhome.ExecViewDB(t, h, "CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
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
	viewhome.ExecViewDB(t, h, "CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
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
	handoffcorpus.WriteViewed(t, h, `{"w1":{"a.go":"s"}}`)
	WriteLogAt(t, filepath.Join(h.Events(), "agent_chat.db"), map[string][]ChatDoc{"c1": {{ID: "c1", Workspace: "w1"}}})
	ledgerPath := filepath.Join(h.Store(), ledgerstore.FileName)
	WriteLedgerRows(t, ledgerPath, handoffcorpus.MoveRow(t, "feat", "abc", "elsewhere"))
	WithDB(t, ledgerPath, func(db *gormdb.DB) {
		require.NoError(t, db.Exec("UPDATE chat_ledger SET body = ?", handoffcorpus.MoveRow(t, "feat", "abc", "").Body).Error)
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

type pendingDestination struct {
	recorder *destination.Recorder
}

func (p pendingDestination) Open(
	context.Context,
	home.Home,
) (
	interface {
		PutFolder(
			ctx context.Context,
			write intake.Write,
		) error
		MintThread(
			ctx context.Context,
			thread intake.Minted,
		) error
		PutOperation(
			ctx context.Context,
			op operation.Operation,
		) error
		Close() error
	},
	error,
) {
	return p.recorder, nil
}

type linkedProject struct {
	home home.Home
	root string
	repo string
	side string
}

func newLinkedProject(t *testing.T) (
	project linkedProject,
) {
	t.Helper()
	base := t.TempDir()
	disk, root := filepath.Join(base, "disk"), filepath.Join(base, "link")
	require.NoError(t, os.MkdirAll(filepath.Join(disk, "app"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(disk, "side"), 0o700))
	require.NoError(t, os.Symlink(disk, root))
	project = linkedProject{
		home: testutil.FixtureHome(t),
		root: root,
		repo: filepath.Join(root, "app"),
		side: filepath.Join(root, "side"),
	}
	project.writeViewStore(t)
	project.writeWorkspaces(t)
	writeRows(t, filepath.Join(project.home.Store(), "agent_chat.db"), "agent_chats_read", map[string]string{
		"c1": `{"id":"c1","title":"Hello","workspaceId":"w1"}`,
	})
	handoffcorpus.WriteViewed(t, project.home, `{"w1":{"a.txt":"sig"}}`)
	WriteLogAt(t, filepath.Join(project.home.Events(), "agent_chat.db"), map[string][]ChatDoc{"c1": {{ID: "c1", Workspace: "w1"}}})
	return project
}

func (p linkedProject) writeViewStore(t *testing.T) {
	t.Helper()
	viewhome.ExecViewDB(t, p.home, fmt.Sprintf(
		"CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT, path TEXT, last_activity DATETIME, `order` INTEGER);"+
			"INSERT INTO projects (id, name, path, `order`) VALUES ('p1','Work','%s',0);"+
			"CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
			"INSERT INTO repositories VALUES ('r1','p1','app','%s','main')",
		p.root, p.repo,
	))
}

func (p linkedProject) writeWorkspaces(t *testing.T) {
	t.Helper()
	writeRows(t, filepath.Join(p.home.Store(), legacyhome.WorkspaceDBFile), "read_workspaces", map[string]string{
		"w0": fmt.Sprintf(`{"id":"w0","repoId":"r1","branch":"main","worktreePath":%q,`+
			`"isDefault":true,"provisioning":"shared","lockOverride":false}`, p.repo),
		"w1": fmt.Sprintf(`{"id":"w1","repoId":"r1","branch":"side","parentId":"w0",`+
			`"worktreePath":%q,"mergeStrategy":"squash"}`, p.side),
	})
}

func writeRows(
	t *testing.T,
	path string,
	table string,
	rows map[string]string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.Exec("CREATE TABLE "+table+" (id TEXT PRIMARY KEY, data BLOB)").Error)
	for id, data := range rows {
		require.NoError(t, db.Exec("INSERT INTO "+table+" VALUES (?, ?)", id, []byte(data)).Error)
	}
	require.NoError(t, location.Close(db))
}

type upgradedProject struct {
	spaces  *spacecorpus.RecordedSpaces
	folders *foldercorpus.RecordedFolders
	threads *threadcorpus.RecordedThreads
	handed  *recordedHandoff
}

func (p linkedProject) upgrade(t *testing.T) (
	upgraded upgradedProject,
) {
	t.Helper()
	upgraded = upgradedProject{
		spaces:  spacecorpus.NewRecordedSpaces(),
		folders: foldercorpus.NewRecordedFolders(),
		threads: threadcorpus.NewRecordedThreads(),
		handed:  &recordedHandoff{},
	}
	recorder := destination.NewRecorder()
	impls := migration.Impls(migration.ImplArgs{
		Spaces:  upgraded.spaces,
		Folders: upgraded.folders,
		Threads: upgraded.threads,
		Pending: pendingDestination{recorder: recorder},
		Handoff: upgraded.handed,
		Moves:   recorder,
		Clock:   destination.FixedClock{},
	})
	for _, number := range []int{catalog.SplitViewDB, catalog.ThreadData, catalog.Drop} {
		impls[number] = apply.Routine{Apply: viewhome.SkipStep}
	}
	sess, err := migration.Begin(t.Context(), p.home, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	require.NoError(t, viewhome.RunAll(t.Context(), sess, impls))
	return upgraded
}

func TestUpgrade_ALinkedProjectKeepsItsGitFactsOnTheFoldersThePersonSees(t *testing.T) {
	project := newLinkedProject(t)

	upgraded := project.upgrade(t)

	repoKey, sideKey := "repo:"+project.repo, "repo:"+project.repo+"/wt:"+project.side
	assert.Equal(t, project.root, upgraded.spaces.Spaces["p1"].Root)
	require.Len(t, upgraded.folders.Folders, 2)
	assert.Equal(t, repoKey, upgraded.folders.Folders["r1"].OwnerKey)
	assert.Equal(t, project.repo, upgraded.folders.Folders["r1"].Path)
	assert.Equal(t, sideKey, upgraded.folders.Folders["w1"].OwnerKey)
	assert.Equal(t, "r1", upgraded.folders.Folders["w1"].Parent)
	assert.Equal(t, "w1", upgraded.threads.Threads["c1"].Placement.Folder)
	assert.Equal(t, project.side, upgraded.threads.Threads["c1"].Record.Cwd)
	assert.Equal(t, map[string]string{
		handoffrecord.LockPrefix + repoKey:   `{"lockOverride":false}`,
		handoffrecord.LockPrefix + sideKey:   `{"mergeStrategy":"squash"}`,
		handoffrecord.ReviewPrefix + sideKey: `{"a.txt":"sig"}`,
	}, upgraded.handed.records)
}
