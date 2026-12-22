package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

var errAbort = errors.New("abort")

type nativeless struct {
	models.Tx
}

func (nativeless) Native() any {
	return nil
}

func TestProject_RollbackRemovesRowsAndFacts(t *testing.T) {
	f := Open(t)
	ctx := context.Background()
	after := AggregateOf(t, UserFolder(t, "first"))

	err := f.Events.Atomically(ctx, func(tx models.Tx) error {
		require.NoError(t, store.Project(ctx, tx, models.Event[ledger.Aggregate]{
			Version:           1,
			Aggregate:         after,
			PreviousAggregate: ledger.NewAggregate(TestSpace),
		}))
		return errAbort
	})

	require.ErrorIs(t, err, errAbort)
	assert.Empty(t, f.Facts(t))
	snapshot, err := f.Store.Get(ctx, TestSpace)
	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
	assert.Zero(t, snapshot.Rev)
}

func TestProject_RefusesATransactionWithoutASQLHandle(t *testing.T) {
	err := store.Project(context.Background(), nativeless{}, models.Event[ledger.Aggregate]{})

	assert.ErrorIs(t, err, store.ErrNativeTx)
}

func placed(
	thread string,
	folder string,
	parent string,
	order int,
) record.PlacementRecord {
	return record.PlacementRecord{
		Thread:       thread,
		Space:        TestSpace,
		Folder:       folder,
		ParentThread: parent,
		Order:        order,
	}
}

func holding(
	rows ...record.PlacementRecord,
) ledger.Aggregate {
	return ledger.Aggregate{Space: TestSpace, Threads: rows}
}

func TestProject_AMovedThreadWritesItsFact(t *testing.T) {
	f := Open(t)

	require.NoError(t, f.Project(t, holding(placed("t1", "a", "", 0)), holding(placed("t1", "", "", 0)), 7))

	facts := f.Facts(t)
	require.Len(t, facts, 1)
	var got struct {
		ID      string
		Name    string
		Target  string
		Space   string
		Payload map[string]string
	}
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &got))
	assert.Equal(t, "space-1/7/t1", got.ID)
	assert.Equal(t, "thread.moved", got.Name)
	assert.Equal(t, "t1", got.Target)
	assert.Equal(t, TestSpace, got.Space)
	assert.Equal(t, map[string]string{"thread": "t1", "from": "a", "to": ""}, got.Payload)
}

func TestProject_ASwapWritesOnePlacementFactPerThreadAndNoMove(t *testing.T) {
	f := Open(t)
	before := holding(placed("t1", "a", "", 0), placed("t2", "a", "", 1))
	after := holding(placed("t1", "a", "", 1), placed("t2", "a", "", 0))

	require.NoError(t, f.Project(t, before, after, 3))

	type head struct {
		ID     string
		Name   string
		Target string
		Space  string
	}
	facts := f.Facts(t)
	require.Len(t, facts, 2)
	var got, other head
	require.NoError(t, json.Unmarshal([]byte(facts[0]), &got))
	require.NoError(t, json.Unmarshal([]byte(facts[1]), &other))
	assert.Equal(t, []string{"thread.placed", "thread.placed"}, []string{got.Name, other.Name})
	assert.Equal(t, "space-1/3/t1", got.ID)
	assert.Equal(t, "t1", got.Target)
	assert.Equal(t, TestSpace, got.Space)
	assert.JSONEq(t, `{"thread":"t1","folder":"a","parent":"","order":1}`, payloadOf(t, facts[0]))
}

func payloadOf(
	t *testing.T,
	raw string,
) string {
	t.Helper()
	var decoded struct {
		Payload json.RawMessage `json:"payload"`
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &decoded))
	return string(decoded.Payload)
}
