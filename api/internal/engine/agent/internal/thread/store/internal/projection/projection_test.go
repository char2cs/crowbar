package projection_test

import (
	"database/sql"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type nativeTx struct {
	asynxModels.Tx
	native any
}

func (n nativeTx) Native() any {
	return n.native
}

func TestProjection_NeedsTheWritersSQLTransaction(t *testing.T) {
	rows, _ := openRows(t)
	projecting := projection.New(rows, &outbox{})

	err := projecting.Project(t.Context(), nativeTx{native: "not a transaction"}, asynxModels.Event[record.Record]{AggregateID: "t1"})

	require.ErrorContains(t, err, "not *sql.Tx")
	_, findErr := rows.Find(t.Context(), "t1")
	assert.ErrorIs(t, findErr, record.ErrNotFound)
}

func TestProjection_SavesTheRowAndEmitsItsFact(t *testing.T) {
	rows, db := openRows(t)
	emitted := &outbox{}
	tx, err := db.BeginTx(t.Context(), &sql.TxOptions{})
	require.NoError(t, err)

	err = projection.New(rows, emitted).Project(t.Context(), nativeTx{native: tx}, asynxModels.Event[record.Record]{
		AggregateID: "t1", EventName: "thread.created.t1", Version: 1, Aggregate: record.Record{ID: "t1", SpaceID: "s1"},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	saved, findErr := rows.Find(t.Context(), "t1")
	require.NoError(t, findErr)
	assert.Equal(t, "s1", saved.SpaceID)
	assert.Len(t, emitted.facts, 1)
}
