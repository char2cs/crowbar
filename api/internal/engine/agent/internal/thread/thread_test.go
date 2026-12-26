package thread_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const threadID = "t1"

type outbox struct{}

func (outbox) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

type running map[string]bool

func (r running) Is(
	id string,
) bool {
	return r[id]
}

func ignoreParked(
	context.Context,
	string,
	error,
) {
}

func openStore(
	t *testing.T,
) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.db")
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	records, err := store.New(t.Context(), db, events, snapshots, outbox{}, ignoreParked, unplaced{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(t.Context())) })
	return records
}

func TestThreadState_IsRunningWhileATurnIsInProgress(t *testing.T) {
	active := running{}
	records := openStore(t)
	threads := thread.New(thread.Deps{Records: records, Running: active})
	_, err := records.Apply(t.Context(), creation.Create{ID: threadID, SpaceID: "s1", Surface: model.SurfaceChat, State: record.StateReady})
	require.NoError(t, err)

	idle, err := threads.State(t.Context(), threadID)
	require.NoError(t, err)
	active[threadID] = true
	busy, err := threads.State(t.Context(), threadID)
	require.NoError(t, err)

	assert.Equal(t, record.StateReady, idle)
	assert.Equal(t, record.StateRunning, busy)
}

func TestThreadGetAndState_OfAMissingThread(t *testing.T) {
	threads := thread.New(thread.Deps{Records: openStore(t), Running: running{}})

	_, getErr := threads.Get(t.Context(), "missing")
	_, stateErr := threads.State(t.Context(), "missing")

	require.ErrorIs(t, getErr, record.ErrNotFound)
	require.ErrorIs(t, stateErr, record.ErrNotFound)
}

type unplaced struct{}

func (unplaced) OwnerOf(
	context.Context,
	domainthread.ID,
) (
	extension.ID,
	error,
) {
	return "", nil
}

func (unplaced) FolderOf(
	context.Context,
	domainthread.ID,
) (
	string,
	error,
) {
	return "", nil
}
