package migration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errCrashed = errors.New("crashed after the step ran")

const createLedger = "CREATE TABLE chat_ledger (chat_id TEXT NOT NULL, seq INTEGER NOT NULL, body BLOB NOT NULL, PRIMARY KEY (chat_id, seq))"

func runThreadData(
	t *testing.T,
	h home.Home,
	impl migrate.Impl,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls()
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[migration.StepThreadData] = impl
	return sess.RunPreOpen(context.Background(), impls)
}

func crashingAfter(
	impl migrate.Impl,
) migrate.Impl {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		if _, err := impl.Apply(ctx, env, cp); err != nil {
			return nil, err
		}
		return nil, errCrashed
	}}
}

func openAgents(
	t *testing.T,
	h home.Home,
) *gormdb.DB {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.Store(), 0o700))
	db, err := storesqlite.OpenDB(filepath.Join(h.Store(), "agents.db"))
	require.NoError(t, err)
	require.NoError(t, db.Exec(createLedger).Error)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func ledgerBody(
	t *testing.T,
	db *gormdb.DB,
	chat string,
) (
	body string,
) {
	t.Helper()
	require.NoError(t, db.Raw("SELECT CAST(body AS TEXT) FROM chat_ledger WHERE chat_id = ? AND seq = 1", chat).Scan(&body).Error)
	return body
}

func lastCounts(
	t *testing.T,
	h home.Home,
) migrate.Counts {
	t.Helper()
	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	return report.Last.Counts
}

func seedThreadData(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	testutil.WriteFile(t, h, "chats/c1/relay/r1.json", "relay")
	testutil.WriteFile(t, h, "chats/c1/prompt-requests/p1.json", "prompt")
	testutil.WriteFile(t, h, "chats/c1/attachments/a1.png", "image")
	testutil.WriteFile(t, h, "projects/p1/r1/workspaces/c1/storages/term/buffer.log", "buffer")
	testutil.WriteFile(t, h, "chats/c2/relay/r2.json", "relay two")
}

func TestThreadDataImpl_MovesEachThreadsDataIntoItsThreadDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)

	require.NoError(t, runThreadData(t, h, migration.ThreadDataImpl()))

	moved := map[string]string{
		"threads/c1/relay/r1.json":            "relay",
		"threads/c1/prompt-requests/p1.json":  "prompt",
		"threads/c1/attachments/a1.png":       "image",
		"threads/c1/terminal/term/buffer.log": "buffer",
		"threads/c2/relay/r2.json":            "relay two",
		"chats/c1/attachments/a1.png":         "image",
	}
	for rel, want := range moved {
		got, err := os.ReadFile(filepath.Join(h.Root(), rel))
		require.NoError(t, err, rel)
		assert.Equal(t, want, string(got), rel)
	}
	for _, gone := range []string{
		"chats/c1/relay",
		"chats/c1/prompt-requests",
		"projects/p1/r1/workspaces/c1/storages",
		"chats/c2/relay",
	} {
		assert.NoDirExists(t, filepath.Join(h.Root(), gone), gone)
	}
	assert.Equal(t, migrate.Counts{"moved_files": 5, "rewritten_refs": 0}, lastCounts(t, h))
}

func TestThreadDataImpl_RewritesStoredAttachmentRefsInTheTranscripts(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	db := openAgents(t, h)
	require.NoError(t, db.Exec("INSERT INTO chat_ledger VALUES ('c1', 1, ?), ('c2', 1, ?)",
		`{"text":"see chats/c1/attachments/a1.png and chats/c1/attachments/a1.png"}`,
		`{"text":"see chats/c1/attachments/a1.png"}`).Error)

	require.NoError(t, runThreadData(t, h, migration.ThreadDataImpl()))

	assert.JSONEq(t, `{"text":"see threads/c1/attachments/a1.png and threads/c1/attachments/a1.png"}`, ledgerBody(t, db, "c1"))
	assert.JSONEq(t, `{"text":"see chats/c1/attachments/a1.png"}`, ledgerBody(t, db, "c2"), "another thread's body is not touched")
	assert.Equal(t, int64(1), lastCounts(t, h)["rewritten_refs"])
}

func TestThreadDataImpl_ARerunAfterACrashMovesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	db := openAgents(t, h)
	require.NoError(t, db.Exec("INSERT INTO chat_ledger VALUES ('c1', 1, ?)", `{"text":"chats/c1/attachments/a1.png"}`).Error)

	err := runThreadData(t, h, crashingAfter(migration.ThreadDataImpl()))
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errCrashed.Error())
	testutil.WriteFile(t, h, "chats/c1/relay/r1.json", "left behind")

	require.NoError(t, runThreadData(t, h, migration.ThreadDataImpl()))

	got, err := os.ReadFile(filepath.Join(h.Root(), "threads/c1/relay/r1.json"))
	require.NoError(t, err)
	assert.Equal(t, "relay", string(got))
	assert.NoDirExists(t, filepath.Join(h.Root(), "chats/c1/relay"), "the original of a checkpointed thread goes")
	assert.JSONEq(t, `{"text":"threads/c1/attachments/a1.png"}`, ledgerBody(t, db, "c1"))
	assert.Equal(t, migrate.Counts{"moved_files": 5, "rewritten_refs": 1}, lastCounts(t, h))
}

func TestThreadDataImpl_NeverOverwritesAFileInTheThreadDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedThreadData(t, h)
	testutil.WriteFile(t, h, "threads/c1/relay/r1.json", "newer")

	require.NoError(t, runThreadData(t, h, migration.ThreadDataImpl()))

	got, err := os.ReadFile(filepath.Join(h.Root(), "threads/c1/relay/r1.json"))
	require.NoError(t, err)
	assert.Equal(t, "newer", string(got))
	assert.Equal(t, int64(4), lastCounts(t, h)["moved_files"])
}

func TestThreadDataImpl_AHomeWithoutThreadDataMovesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)

	require.NoError(t, runThreadData(t, h, migration.ThreadDataImpl()))

	assert.NoDirExists(t, filepath.Join(h.Root(), "threads"))
}
