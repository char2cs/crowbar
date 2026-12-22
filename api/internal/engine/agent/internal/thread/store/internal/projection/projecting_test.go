package projection_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

type nativeTx struct {
	asynxModels.Tx
	native any
}

func (n nativeTx) Native() any {
	return n.native
}

type writer struct {
	saved   []record.Record
	removed []string
}

func (w *writer) Save(
	_ context.Context,
	_ *sql.Tx,
	row record.Record,
) error {
	w.saved = append(w.saved, row)
	return nil
}

func (w *writer) Remove(
	_ context.Context,
	_ *sql.Tx,
	id string,
) error {
	w.removed = append(w.removed, id)
	return nil
}

func openDB(
	t *testing.T,
) *sql.DB {
	t.Helper()
	gormDB, err := sqlite.OpenDB(t.TempDir() + "/agent.db")
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestProjection_NeedsTheWritersSQLTransaction(t *testing.T) {
	rows := &writer{}
	projecting := projection.New(rows, &outbox{})

	err := projecting.Project(t.Context(), nativeTx{native: "not a transaction"}, asynxModels.Event[record.Record]{AggregateID: "t1"})

	require.ErrorContains(t, err, "not *sql.Tx")
	assert.Empty(t, rows.saved)
}

func TestProjection_SavesTheRowAndEmitsItsFact(t *testing.T) {
	rows, db := &writer{}, openDB(t)
	emitted := &outbox{}
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)

	err = projection.New(rows, emitted).Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: "thread.created.t1", Version: 1, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	require.Len(t, rows.saved, 1)
	assert.Equal(t, "s1", rows.saved[0].SpaceID)
	assert.Len(t, emitted.facts, 1)
}
