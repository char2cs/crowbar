package outbox_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

func openOutbox(
	t *testing.T,
	path string,
) (
	db *gorm.DB,
	box *outbox.Outbox,
) {
	t.Helper()
	var err error
	db, err = storesqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	box, err = outbox.New(context.Background(), db)
	require.NoError(t, err)
	return db, box
}

func facts(
	t *testing.T,
	box *outbox.Outbox,
	after int64,
	limit int,
) (
	out []string,
) {
	t.Helper()
	entries, err := box.ReadFrom(context.Background(), after, limit)
	require.NoError(t, err)
	out = make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, string(e.Fact))
	}
	return out
}

var _ port.Source = (*outbox.Outbox)(nil)

func TestReadFrom_OrdersBySequenceAndHonoursCursorAndLimit(t *testing.T) {
	db, box := openOutbox(t, filepath.Join(t.TempDir(), "a.db"))
	appendAll(t, db, "one", "two", "three")

	for _, tc := range []struct {
		name  string
		after int64
		limit int
		want  []string
	}{
		{"all", 0, 10, []string{"one", "two", "three"}},
		{"limited", 0, 2, []string{"one", "two"}},
		{"after cursor", 1, 10, []string{"two", "three"}},
		{"past end", 3, 10, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, facts(t, box, tc.after, tc.limit))
		})
	}
}

func TestTrim_DropsUpToAndKeepsSequenceMonotonic(t *testing.T) {
	db, box := openOutbox(t, filepath.Join(t.TempDir(), "a.db"))
	appendAll(t, db, "one", "two", "three")

	require.NoError(t, box.Trim(context.Background(), 2))
	assert.Equal(t, []string{"three"}, facts(t, box, 0, 10))

	require.NoError(t, box.Trim(context.Background(), 3))
	appendAll(t, db, "four")
	entries, err := box.ReadFrom(context.Background(), 0, 10)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, int64(4), entries[0].Seq)
}

func TestOutbox_OwnerFilesHaveIndependentSequences(t *testing.T) {
	dir := t.TempDir()
	dbA, boxA := openOutbox(t, filepath.Join(dir, "a.db"))
	dbB, boxB := openOutbox(t, filepath.Join(dir, "b.db"))

	appendAll(t, dbA, "a1", "a2", "a3")
	appendAll(t, dbB, "b1")

	entriesB, err := boxB.ReadFrom(context.Background(), 0, 10)
	require.NoError(t, err)
	require.Len(t, entriesB, 1)
	assert.Equal(t, int64(1), entriesB[0].Seq)
	require.NoError(t, boxA.Trim(context.Background(), 3))
	assert.Equal(t, []string{"b1"}, facts(t, boxB, 0, 10))
}

func TestOutbox_RowsSurviveReopenUntilTrimmed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	db, _ := openOutbox(t, path)
	appendAll(t, db, "pending-1", "pending-2")
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	_, reopened := openOutbox(t, path)

	assert.Equal(t, []string{"pending-1", "pending-2"}, facts(t, reopened, 0, 10))
}
