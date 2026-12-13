package thread_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

const (
	spaceID    = "s1"
	threadID   = "t1"
	insertFact = "INSERT INTO fake_outbox (id, name, target) VALUES (?, ?, ?)"
	countFacts = "SELECT COUNT(*) FROM fake_outbox"
)

func createdAt() time.Time {
	return time.Unix(100, 0).UTC()
}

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
	records *thread.RecordStore
	db      *sql.DB
	outbox  *outbox
	path    string
}

func openDB(
	t *testing.T,
	path string,
) *sql.DB {
	t.Helper()
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE IF NOT EXISTS fake_outbox (id TEXT, name TEXT, target TEXT)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func openAt(
	t *testing.T,
	path string,
) harness {
	t.Helper()
	db := openDB(t, path)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	box := &outbox{}
	records, err := thread.NewRecordStore(t.Context(), db, events, snapshots, box, ignoreParked)
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(t.Context())) })
	return harness{records: records, db: db, outbox: box, path: path}
}

func open(
	t *testing.T,
) harness {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "agent.db"))
}

func (h harness) create(
	t *testing.T,
	id string,
	space string,
) thread.Record {
	t.Helper()
	record, err := h.records.Apply(t.Context(), thread.RecordCreate{
		ID: id, SpaceID: space, Cwd: "/work", Surface: thread.SurfaceChat, ProviderID: "claude", Now: createdAt(),
	})
	require.NoError(t, err)
	return record
}

func (h harness) factCount(
	t *testing.T,
) (
	count int,
) {
	t.Helper()
	require.NoError(t, h.db.QueryRowContext(t.Context(), countFacts).Scan(&count))
	return count
}

func TestRecords_CreateCommitsTheRecordAndItsFactTogether(t *testing.T) {
	h := open(t)

	record := h.create(t, threadID, spaceID)

	got, err := h.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, record, got)
	assert.Equal(t, thread.Record{
		ID: threadID, SpaceID: spaceID, Cwd: "/work", Surface: "chat", ProviderID: "claude", CreatedAt: createdAt(),
	}, got)
	assert.Equal(t, []event.Name{event.ThreadCreated}, h.outbox.names())
	assert.Equal(t, 1, h.factCount(t))
}

func TestRecords_EveryWriteEmitsItsFact(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.create(t, threadID, spaceID)

	_, err := h.records.Apply(ctx, thread.RecordSetTitle{ThreadID: threadID, Title: "Notes", Source: "user"})
	require.NoError(t, err)
	_, err = h.records.Apply(ctx, thread.RecordSetSelection{ThreadID: threadID, Model: "m", Effort: "high"})
	require.NoError(t, err)
	require.NoError(t, h.records.Forget(ctx, threadID))

	assert.Equal(t, []event.Name{
		event.ThreadCreated, event.ThreadChanged, event.ThreadChanged, event.ThreadDeleted,
	}, h.outbox.names())
	assert.Equal(t, 4, h.factCount(t))
	_, err = h.records.Get(ctx, threadID)
	assert.ErrorIs(t, err, thread.ErrNotFound)
}

func TestRecords_AFailedEmitRollsBackTheWriteAndTheFact(t *testing.T) {
	h := open(t)
	h.outbox.failOn = event.ThreadCreated
	ctx := t.Context()

	_, err := h.records.Apply(ctx, thread.RecordCreate{ID: threadID, SpaceID: spaceID})

	require.ErrorIs(t, err, assert.AnError)
	_, getErr := h.records.Get(ctx, threadID)
	require.ErrorIs(t, getErr, thread.ErrNotFound)
	_, loadErr := h.records.Load(ctx, threadID)
	require.ErrorIs(t, loadErr, thread.ErrNotFound)
	assert.Zero(t, h.factCount(t))
}

func TestRecords_AFailedChangeEmitKeepsThePreviousRecord(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.create(t, threadID, spaceID)
	h.outbox.failOn = event.ThreadChanged

	_, err := h.records.Apply(ctx, thread.RecordSetTitle{ThreadID: threadID, Title: "Lost"})

	require.ErrorIs(t, err, assert.AnError)
	got, getErr := h.records.Get(ctx, threadID)
	require.NoError(t, getErr)
	assert.Empty(t, got.Title)
	assert.Equal(t, 1, h.factCount(t))
}

func idsOf(
	records []thread.Record,
) (
	ids []string,
) {
	ids = make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return ids
}

func TestRecords_ListsEveryThreadInIDOrder(t *testing.T) {
	h := open(t)
	h.create(t, "b", "s2")
	h.create(t, "a", "s1")
	h.create(t, "c", "s1")

	got, err := h.records.List(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, idsOf(got))
}

func TestRecords_ListsBySpace(t *testing.T) {
	h := open(t)
	h.create(t, "b", "s2")
	h.create(t, "a", "s1")
	h.create(t, "c", "s1")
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
			got, err := h.records.ListBySpace(t.Context(), tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.ids, idsOf(got))
		})
	}
}

func TestRecords_AMissingThreadIsNotFound(t *testing.T) {
	h := open(t)
	ctx := t.Context()

	_, loadErr := h.records.Load(ctx, "ghost")
	forgetErr := h.records.Forget(ctx, "ghost")
	_, getErr := h.records.Get(ctx, "ghost")

	for _, err := range []error{loadErr, forgetErr, getErr} {
		var coded *problem.Error
		require.ErrorIs(t, err, thread.ErrNotFound)
		require.ErrorAs(t, err, &coded)
		assert.Equal(t, problem.NotFound, coded.Code)
	}
}

func TestRecords_LoadReadsTheEventLogAndGetTheProjection(t *testing.T) {
	h := open(t)
	ctx := t.Context()
	h.create(t, threadID, spaceID)

	loaded, err := h.records.Load(ctx, threadID)
	require.NoError(t, err)
	got, err := h.records.Get(ctx, threadID)
	require.NoError(t, err)

	assert.Equal(t, loaded, got)
}

func TestRecords_ReopeningKeepsTheRowsAndHealsAnEmptyReadModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.db")
	first := openAt(t, path)
	first.create(t, threadID, spaceID)
	_, err := first.db.ExecContext(t.Context(), "DELETE FROM thread_records")
	require.NoError(t, err)
	require.NoError(t, first.records.Shutdown(t.Context()))

	second := openAt(t, path)

	got, err := second.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, spaceID, got.SpaceID)
	assert.Empty(t, second.outbox.names(), "healing re-announces nothing")
}

func ignoreParked(
	context.Context,
	string,
	error,
) {
}
