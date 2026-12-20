package store_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	spaceID    = "s1"
	threadID   = "t1"
	countFacts = "SELECT COUNT(*) FROM fake_outbox"
	createFake = "CREATE TABLE IF NOT EXISTS fake_outbox (id TEXT, name TEXT, target TEXT)"
	insertFact = "INSERT INTO fake_outbox (id, name, target) VALUES (?, ?, ?)"
)

type outbox struct {
	mu     sync.Mutex
	facts  []event.Fact
	failOn event.Name
}

func (o *outbox) Emit(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	conn, ok := tx.(*sql.Tx)
	if !ok {
		return errors.New("outbox: not the writer's transaction")
	}
	if _, err := conn.ExecContext(ctx, insertFact, fact.ID, fact.Name, fact.Target); err != nil {
		return err
	}
	if fact.Name == o.failOn {
		return assert.AnError
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.facts = append(o.facts, fact)
	return nil
}

func (o *outbox) names() (
	names []event.Name,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	names = make([]event.Name, 0, len(o.facts))
	for _, fact := range o.facts {
		names = append(names, fact.Name)
	}
	return names
}

type harness struct {
	Records *store.Store
	DB      *sql.DB
	Outbox  *outbox
}

func createdAt() time.Time {
	return time.Unix(100, 0).UTC()
}

func ignoreParked(
	context.Context,
	string,
	error,
) {
}

func openAt(
	t *testing.T,
	path string,
) harness {
	t.Helper()
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), createFake)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	box := &outbox{}
	records, err := store.New(t.Context(), db, events, snapshots, box, ignoreParked)
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(t.Context())) })
	return harness{Records: records, DB: db, Outbox: box}
}

func open(
	t *testing.T,
) harness {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "agent.db"))
}

func (h harness) Create(
	t *testing.T,
	id string,
	space string,
) record.Record {
	t.Helper()
	created, err := h.Records.Apply(t.Context(), creation.Create{
		ID: id, SpaceID: space, Cwd: "/work", Surface: model.SurfaceChat, ProviderID: "claude", Now: createdAt(),
	})
	require.NoError(t, err)
	return created
}

func (h harness) FactCount(
	t *testing.T,
) (
	count int,
) {
	t.Helper()
	require.NoError(t, h.DB.QueryRowContext(t.Context(), countFacts).Scan(&count))
	return count
}

func TestRecords_CreateCommitsTheRecordAndItsFactTogether(t *testing.T) {
	h := open(t)

	created := h.Create(t, threadID, spaceID)

	got, err := h.Records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, created, got)
	assert.Equal(t, record.Record{
		ID: threadID, SpaceID: spaceID, Cwd: "/work", Surface: "chat", ProviderID: "claude", CreatedAt: createdAt(),
	}, got)
	assert.Equal(t, []event.Name{event.ThreadCreated}, h.Outbox.names())
	assert.Equal(t, 1, h.FactCount(t))
}

func TestRecords_EveryWriteEmitsItsFact(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.Create(t, threadID, spaceID)

	_, err := h.Records.Apply(ctx, command.SetTitle{ThreadID: threadID, Title: "Notes", Source: "user"})
	require.NoError(t, err)
	_, err = h.Records.Apply(ctx, command.SetSelection{ThreadID: threadID, Model: "m", Effort: "high"})
	require.NoError(t, err)
	require.NoError(t, h.Records.Forget(ctx, threadID))

	assert.Equal(t, []event.Name{
		event.ThreadCreated, event.ThreadChanged, event.ThreadChanged, event.ThreadDeleted,
	}, h.Outbox.names())
	assert.Equal(t, 4, h.FactCount(t))
	_, err = h.Records.Get(ctx, threadID)
	assert.ErrorIs(t, err, record.ErrNotFound)
}

func TestRecords_AFailedEmitRollsBackTheWriteAndTheFact(t *testing.T) {
	h := open(t)
	h.Outbox.failOn = event.ThreadCreated
	ctx := t.Context()

	_, err := h.Records.Apply(ctx, creation.Create{ID: threadID, SpaceID: spaceID})

	require.ErrorIs(t, err, assert.AnError)
	_, getErr := h.Records.Get(ctx, threadID)
	require.ErrorIs(t, getErr, record.ErrNotFound)
	_, loadErr := h.Records.Load(ctx, threadID)
	require.ErrorIs(t, loadErr, record.ErrNotFound)
	assert.Zero(t, h.FactCount(t))
}

func TestRecords_AFailedChangeEmitKeepsThePreviousRecord(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.Create(t, threadID, spaceID)
	h.Outbox.failOn = event.ThreadChanged

	_, err := h.Records.Apply(ctx, command.SetTitle{ThreadID: threadID, Title: "Lost"})

	require.ErrorIs(t, err, assert.AnError)
	got, getErr := h.Records.Get(ctx, threadID)
	require.NoError(t, getErr)
	assert.Empty(t, got.Title)
	assert.Equal(t, 1, h.FactCount(t))
}

func idsOf(
	records []record.Record,
) (
	ids []string,
) {
	ids = make([]string, 0, len(records))
	for _, row := range records {
		ids = append(ids, row.ID)
	}
	return ids
}

func TestRecords_ListsEveryThreadInIDOrder(t *testing.T) {
	h := open(t)
	h.Create(t, "b", "s2")
	h.Create(t, "a", "s1")
	h.Create(t, "c", "s1")

	got, err := h.Records.List(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, idsOf(got))
}

func TestRecords_ListsBySpace(t *testing.T) {
	h := open(t)
	h.Create(t, "b", "s2")
	h.Create(t, "a", "s1")
	h.Create(t, "c", "s1")
	tests := []struct {
		space string
		ids   []string
	}{
		{"s1", []string{"a", "c"}},
		{"s2", []string{"b"}},
		{"s9", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.space, func(t *testing.T) {
			got, err := h.Records.ListBySpace(t.Context(), tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.ids, idsOf(got))
		})
	}
}

func TestRecords_AMissingThreadIsNotFound(t *testing.T) {
	h := open(t)
	ctx := t.Context()

	_, loadErr := h.Records.Load(ctx, "ghost")
	forgetErr := h.Records.Forget(ctx, "ghost")
	_, getErr := h.Records.Get(ctx, "ghost")

	for _, err := range []error{loadErr, forgetErr, getErr} {
		var coded *problem.Error
		require.ErrorIs(t, err, record.ErrNotFound)
		require.ErrorAs(t, err, &coded)
		assert.Equal(t, problem.NotFound, coded.Code)
	}
}

func TestRecords_LoadReadsTheEventLogAndGetTheProjection(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.Create(t, threadID, spaceID)

	loaded, err := h.Records.Load(ctx, threadID)
	require.NoError(t, err)
	got, err := h.Records.Get(ctx, threadID)
	require.NoError(t, err)

	assert.Equal(t, loaded, got)
}

func TestRecords_ReopeningKeepsTheRowsAndHealsAnEmptyReadModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.db")
	first := openAt(t, path)
	first.Create(t, threadID, spaceID)
	_, err := first.DB.ExecContext(t.Context(), "DELETE FROM thread_records")
	require.NoError(t, err)
	require.NoError(t, first.Records.Shutdown(t.Context()))

	second := openAt(t, path)

	got, err := second.Records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, spaceID, got.SpaceID)
	assert.Empty(t, second.Outbox.names(), "healing re-announces nothing")
}
