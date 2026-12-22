package placementsfix

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"

	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
)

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
	require.NoError(t, os.MkdirAll(filepath.Dir(path), place.StoreDirMode))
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
