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
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

var (
	_ port.Log             = (*buslog.Log)(nil)
	_ port.DeadLetters     = (*buslog.Log)(nil)
	_ port.DeadLetterCount = (*buslog.Log)(nil)
)

func epoch() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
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
) *buslog.Log {
	t.Helper()
	l, err := buslog.New(openDB(t, filepath.Join(t.TempDir(), "bus.db")))
	require.NoError(t, err)
	return l
}

func fact(
	source string,
	seq int64,
	created time.Time,
) port.Fact {
	return port.Fact{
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
	l *buslog.Log,
	source string,
	order []int64,
) {
	t.Helper()
	for _, seq := range order {
		require.NoError(t, l.Append(context.Background(), fact(source, seq, epoch())))
	}
}

func seqs(
	facts []port.Fact,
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
	first, err := buslog.New(openDB(t, path))
	require.NoError(t, err)
	require.NoError(t, first.Append(ctx, fact("space", 1, epoch())))
	require.NoError(t, first.Advance(ctx, "git", "space", 1))

	second, err := buslog.New(openDB(t, path))
	require.NoError(t, err)

	facts, err := second.ReadFrom(ctx, "space", 0, 10)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, seqs(facts))
	seq, err := second.Cursor(ctx, "git", "space")
	require.NoError(t, err)
	require.Equal(t, int64(1), seq)
}
