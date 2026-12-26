package eventstore

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"
	"github.com/char2cs/asynx/store/storetest"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	prodSnapshotBlobs = 4013
	prodSnapshotBytes = 672
)

func newTestSnapshotStore(tb testing.TB) (store models.SnapshotStore) {
	tb.Helper()
	store, err := NewSnapshotStore(":memory:")
	require.NoError(tb, err)
	return store
}

func rowCount(
	tb testing.TB,
	s models.SnapshotStore,
	aggregateID string,
) (count int64) {
	tb.Helper()
	impl, ok := s.(*snapshotStore)
	require.True(tb, ok, "expected concrete *snapshotStore")
	require.NoError(tb, impl.db.
		Model(&snapshotEntry{}).
		Where("aggregate_id = ?", aggregateID).
		Count(&count).Error)
	return count
}

func TestSnapshotStore_Conformance(t *testing.T) {
	storetest.RunSnapshots(t, func(t *testing.T) models.SnapshotStore {
		t.Helper()
		s, err := NewSnapshotStore(filepath.Join(t.TempDir(), "snapshots.db"))
		require.NoError(t, err)
		return s
	})
}

func TestNewSnapshotStore_InvalidPath_ReturnsError(t *testing.T) {
	_, err := NewSnapshotStore("/nonexistent-dir-crowbar/snap.sqlite")
	assert.Error(t, err)
}

func TestNewSnapshotStore_ReadonlyDB_FailsToOpen(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "ro.sqlite")

	s, err := NewSnapshotStore(path)
	require.NoError(t, err)
	closer, ok := s.(interface{ Close() error })
	require.True(t, ok)
	require.NoError(t, closer.Close())

	require.NoError(t, os.Chmod(path, 0o444))
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() {
		require.NoError(t, os.Chmod(dir, 0o755))
		require.NoError(t, os.Chmod(path, 0o644))
	})

	_, err = NewSnapshotStore(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "readonly database")
}

func TestNewSnapshotStore_IsSynchronousNormal(t *testing.T) {
	s, err := NewSnapshotStore(filepath.Join(t.TempDir(), "snapshots.db"))
	require.NoError(t, err)
	ss, ok := s.(*snapshotStore)
	require.True(t, ok, "NewSnapshotStore returned %T", s)
	var mode int
	require.NoError(t, ss.db.Raw("PRAGMA synchronous").Scan(&mode).Error)
	assert.Equal(t, synchronousNormal, mode)
}

func TestSnapshotStore_Put_ThenGet(t *testing.T) {
	s := newTestSnapshotStore(t)
	ctx := context.Background()
	require.NoError(t, s.Put(ctx, "agg-1", 1, []byte("v1")))

	data, found, err := s.Get(ctx, "agg-1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, []byte("v1"), data)
}

func TestSnapshotStore_Get_Missing_NotAnError(t *testing.T) {
	s := newTestSnapshotStore(t)
	data, found, err := s.Get(context.Background(), "never-snapshotted")
	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, data)
}

func TestSnapshotStore_Put_Twice_Upserts_SingleRow(t *testing.T) {
	s := newTestSnapshotStore(t)
	ctx := context.Background()
	require.NoError(t, s.Put(ctx, "agg-1", 1, []byte("v1")))
	require.NoError(t, s.Put(ctx, "agg-1", 2, []byte("v2")))
	require.NoError(t, s.Put(ctx, "agg-1", 3, []byte("v3")))

	data, found, err := s.Get(ctx, "agg-1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, []byte("v3"), data)

	assert.Equal(t, int64(1), rowCount(t, s, "agg-1"),
		"upsert must keep exactly one row per aggregate")
}

func TestSnapshotStore_Put_OlderVersion_DoesNotOverwrite(t *testing.T) {
	s := newTestSnapshotStore(t)
	ctx := context.Background()
	require.NoError(t, s.Put(ctx, "agg-1", 5, []byte("newer")))
	require.NoError(t, s.Put(ctx, "agg-1", 2, []byte("older")))

	data, found, err := s.Get(ctx, "agg-1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, []byte("newer"), data,
		"an older-version Put must not clobber a newer snapshot")

	assert.Equal(t, int64(1), rowCount(t, s, "agg-1"))
}

func TestSnapshotStore_Put_EqualVersion_DoesNotOverwrite(t *testing.T) {
	s := newTestSnapshotStore(t)
	ctx := context.Background()
	require.NoError(t, s.Put(ctx, "agg-1", 3, []byte("first")))
	require.NoError(t, s.Put(ctx, "agg-1", 3, []byte("second")))

	data, _, err := s.Get(ctx, "agg-1")
	require.NoError(t, err)
	assert.Equal(t, []byte("first"), data,
		"guard is strict >, so an equal-version Put is a no-op")
}

func TestSnapshotStore_Delete_RemovesSnapshot(t *testing.T) {
	s := newTestSnapshotStore(t)
	ctx := context.Background()
	require.NoError(t, s.Put(ctx, "agg-1", 1, []byte("v1")))
	require.NoError(t, s.Delete(ctx, "agg-1"))

	_, found, err := s.Get(ctx, "agg-1")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestSnapshotStore_Delete_Idempotent(t *testing.T) {
	s := newTestSnapshotStore(t)
	assert.NoError(t, s.Delete(context.Background(), "never-existed"))
}

func TestSnapshotStore_ContextCancelled_EveryOperationFails(t *testing.T) {
	s := newTestSnapshotStore(t)
	_, _, getErr := s.Get(cancelledCtx(), "agg-1")
	require.Error(t, getErr)
	putErr := s.Put(cancelledCtx(), "agg-1", 1, []byte("v1"))
	require.Error(t, putErr)
	require.Error(t, s.Delete(cancelledCtx(), "agg-1"))
}

func TestSnapshotStore_Close_Success(t *testing.T) {
	s, err := NewSnapshotStore(":memory:")
	require.NoError(t, err)
	type closer interface{ Close() error }
	cl, ok := s.(closer)
	require.True(t, ok, "expected snapshotStore to implement io.Closer")
	assert.NoError(t, cl.Close())
}

func BenchmarkSnapshotRead_New_Get(b *testing.B) {
	s, err := NewSnapshotStore(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	id := "ws-heavy"
	blob := bytes.Repeat([]byte("x"), prodSnapshotBytes)
	for v := 1; v <= prodSnapshotBlobs; v++ {
		if err := s.Put(ctx, id, int64(v), blob); err != nil {
			b.Fatal(err)
		}
	}
	if n := rowCount(b, s, id); n != 1 {
		b.Fatalf("upsert must collapse to one row, got %d", n)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, found, err := s.Get(ctx, id)
		if err != nil {
			b.Fatal(err)
		}
		if !found {
			b.Fatal("snapshot must be found")
		}
	}
}
