package fixture

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

const (
	SpaceID    = "s1"
	ThreadID   = "t1"
	countFacts = "SELECT COUNT(*) FROM fake_outbox"
	createFake = "CREATE TABLE IF NOT EXISTS fake_outbox (id TEXT, name TEXT, target TEXT)"
)

type Harness struct {
	Records *store.Store
	DB      *sql.DB
	Outbox  *Outbox
	Path    string
}

func CreatedAt() time.Time {
	return time.Unix(100, 0).UTC()
}

func IgnoreParked(
	context.Context,
	string,
	error,
) {
}

func OpenDB(
	t *testing.T,
	path string,
) *sql.DB {
	t.Helper()
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), createFake)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func OpenAt(
	t *testing.T,
	path string,
) Harness {
	t.Helper()
	db := OpenDB(t, path)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	box := &Outbox{}
	records, err := store.New(t.Context(), db, events, snapshots, box, IgnoreParked)
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(t.Context())) })
	return Harness{Records: records, DB: db, Outbox: box, Path: path}
}

func Open(
	t *testing.T,
) Harness {
	t.Helper()
	return OpenAt(t, filepath.Join(t.TempDir(), "agent.db"))
}

func (h Harness) Create(
	t *testing.T,
	id string,
	space string,
) record.Record {
	t.Helper()
	created, err := h.Records.Apply(t.Context(), create.Create{
		ID: id, SpaceID: space, Cwd: "/work", Surface: record.SurfaceChat, ProviderID: "claude", Now: CreatedAt(),
	})
	require.NoError(t, err)
	return created
}

func (h Harness) FactCount(
	t *testing.T,
) (
	count int,
) {
	t.Helper()
	require.NoError(t, h.DB.QueryRowContext(t.Context(), countFacts).Scan(&count))
	return count
}

func (h Harness) CreateIn(
	t *testing.T,
	state string,
) {
	t.Helper()
	_, err := h.Records.Apply(t.Context(), create.Create{ID: ThreadID, SpaceID: SpaceID, State: state})
	require.NoError(t, err)
}
