package projection_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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

type folders struct {
	at       map[thread.ID]string
	owners   map[thread.ID]extension.ID
	err      error
	ownerErr error
}

func (f folders) OwnerOf(
	_ context.Context,
	id thread.ID,
) (
	extension.ID,
	error,
) {
	return f.owners[id], f.ownerErr
}

func (f folders) FolderOf(
	_ context.Context,
	id thread.ID,
) (
	string,
	error,
) {
	return f.at[id], f.err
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
	projecting := projection.New(rows, &outbox{}, folders{})

	err := projecting.Project(t.Context(), nativeTx{native: "not a transaction"}, asynxModels.Event[record.Record]{AggregateID: "t1"})

	require.ErrorContains(t, err, "not *sql.Tx")
	assert.Empty(t, rows.saved)
}

func TestProjection_SavesTheRowAndEmitsItsFact(t *testing.T) {
	rows, db := &writer{}, openDB(t)
	emitted := &outbox{}
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)

	err = projection.New(rows, emitted, folders{}).Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: "thread.created.t1", Version: 1, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	require.Len(t, rows.saved, 1)
	assert.Equal(t, "s1", rows.saved[0].SpaceID)
	assert.Len(t, emitted.facts, 1)
}

func TestProjection_AFolderThatCannotBeReadFailsTheDelete(t *testing.T) {
	db, emitted, boom := openDB(t), &outbox{}, errors.New("boom")
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)
	projecting := projection.New(&writer{}, emitted, folders{err: boom})

	err = projecting.Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: asynxModels.ForgetEventName, Version: 2, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, tx.Rollback())

	require.ErrorIs(t, err, boom)
	assert.Empty(t, emitted.facts)
}

func TestProjection_ADeleteNamesTheOwnerOfTheFolderItLeft(t *testing.T) {
	db, emitted := openDB(t), &outbox{}
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)
	held := folders{at: map[thread.ID]string{"t1": "deep"}, owners: map[thread.ID]extension.ID{"t1": "git"}}

	err = projection.New(&writer{}, emitted, held).Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: asynxModels.ForgetEventName, Version: 2, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	require.Len(t, emitted.facts, 1)
	assert.Contains(t, string(emitted.facts[0].Payload), `"folderOwner":"git"`)
}

func TestProjection_AnOwnerThatCannotBeReadFailsTheDelete(t *testing.T) {
	db, emitted, boom := openDB(t), &outbox{}, errors.New("boom")
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)
	projecting := projection.New(&writer{}, emitted, folders{ownerErr: boom})

	err = projecting.Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: asynxModels.ForgetEventName, Version: 2, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, tx.Rollback())

	require.ErrorIs(t, err, boom)
	assert.Empty(t, emitted.facts)
}
