package log_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func epoch() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

func open(
	t *testing.T,
	path string,
) (
	buslog.Log,
	error,
) {
	t.Helper()
	db := openDB(t, path)
	return buslog.New(db, db)
}

func openDB(
	t *testing.T,
	path string,
) *gorm.DB {
	t.Helper()
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func openLog(
	t *testing.T,
) buslog.Log {
	t.Helper()
	l, err := open(t, filepath.Join(t.TempDir(), "bus.db"))
	require.NoError(t, err)
	return l
}

func fact(
	source string,
	seq int64,
	created time.Time,
) journal.LogFact {
	return journal.LogFact{
		Source:  source,
		Seq:     seq,
		ID:      source + "-event",
		Name:    "thread.created",
		Payload: []byte("{}"),
		Created: created,
	}
}

func appendAll(
	t *testing.T,
	l buslog.Log,
	source string,
	order []int64,
) {
	t.Helper()
	for _, seq := range order {
		require.NoError(t, l.Append(context.Background(), fact(source, seq, epoch())))
	}
}

func seqs(
	facts []journal.LogFact,
) (
	out []int64,
) {
	for _, f := range facts {
		out = append(out, f.Seq)
	}
	return out
}

func TestNewPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bus.db")
	ctx := context.Background()
	first, err := open(t, path)
	require.NoError(t, err)
	require.NoError(t, first.Append(ctx, fact("space", 1, epoch())))
	require.NoError(t, first.Advance(ctx, "git", "space", 1))

	second, err := open(t, path)
	require.NoError(t, err)

	facts, err := second.ReadFrom(ctx, "space", 0, 10)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, seqs(facts))
	seq, err := second.Cursor(ctx, "git", "space")
	require.NoError(t, err)
	require.Equal(t, int64(1), seq)
}

func schemaNames(
	t *testing.T,
	db *gorm.DB,
) (
	names []string,
) {
	t.Helper()
	require.NoError(t, db.Raw("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").Scan(&names).Error)
	return names
}

func TestNewKeepsTheStoredSchemaNames(t *testing.T) {
	db := openDB(t, filepath.Join(t.TempDir(), "bus.db"))

	_, err := buslog.New(db, db)

	require.NoError(t, err)
	require.Equal(t, []string{"idx_log_facts_created", "log_cursors", "log_dead_letters", "log_facts", "log_floors"}, schemaNames(t, db))
}
