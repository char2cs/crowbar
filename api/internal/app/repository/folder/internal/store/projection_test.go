package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	in string,
	order int,
) record.PlacementRecord {
	return record.PlacementRecord{
		Thread: thread,
		Space:  TestSpace,
		Folder: in,
		Order:  order,
	}
}

func holding(
	rows ...record.PlacementRecord,
) ledger.Aggregate {
	return ledger.Aggregate{Space: TestSpace, Threads: rows}
}

func TestProject_AMovedThreadWritesItsFact(t *testing.T) {
	f := Open(t)

	require.NoError(t, f.Project(t, holding(placed("t1", "a", 0)), holding(placed("t1", "", 0)), 7))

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
	before := holding(placed("t1", "a", 0), placed("t2", "a", 1))
	after := holding(placed("t1", "a", 1), placed("t2", "a", 0))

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

func shifted(
	rows int,
	by int,
) ledger.Aggregate {
	held := make([]record.PlacementRecord, 0, rows)
	for index := range rows {
		held = append(held, placed(fmt.Sprintf("t%05d", index), "a", index+by))
	}
	return holding(held...)
}

func ofVersion(
	entries []journal.Entry,
	version int,
) (
	facts []string,
) {
	for _, entry := range entries {
		if strings.Contains(string(entry.Fact), fmt.Sprintf("/%d/", version)) {
			facts = append(facts, string(entry.Fact))
		}
	}
	return facts
}

func TestProject_WritesEveryShiftedRowAndFact(t *testing.T) {
	for _, rows := range []int{1, 100, 101, 2001} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			f := Open(t)
			require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), shifted(rows, 0), 1))
			require.NoError(t, f.Project(t, shifted(rows, 0), shifted(rows, 1), 2))
			require.NoError(t, f.Project(t, shifted(rows, 1), ledger.NewAggregate(TestSpace), 3))

			entries, err := f.Box.ReadFrom(context.Background(), 0, 3*rows+10)

			require.NoError(t, err)
			positions := ofVersion(entries, 2)
			require.Len(t, positions, rows)
			assert.Contains(t, positions[0], `t00000`)
			assert.Contains(t, positions[rows-1], fmt.Sprintf("t%05d", rows-1))
			snapshot, err := f.Store.Get(context.Background(), TestSpace)
			require.NoError(t, err)
			assert.Empty(t, snapshot.Tree.Placements())
		})
	}
}

func BenchmarkProjectShiftingEveryThread(b *testing.B) {
	f := Open(b)
	require.NoError(b, f.Project(b, ledger.NewAggregate(TestSpace), shifted(2000, 0), 1))
	version := int64(1)
	b.ReportAllocs()
	for b.Loop() {
		version++
		before, after := shifted(2000, int(version%2)), shifted(2000, int((version+1)%2))
		require.NoError(b, f.Project(b, before, after, version))
	}
}

func TestProject_ANewRowInALargeLevelWritesOnlyItsOwnFacts(t *testing.T) {
	tests := []struct {
		name   string
		insert func(domaintree.Tree) (domaintree.Tree, error)
		wrote  []string
	}{
		{"a thread at the front", newThreadAt(0), nil},
		{"a thread at the end", newThreadAt(1 << 20), nil},
		{"a folder at the front", newFolderAt(t, 0), []string{"new"}},
		{"a folder at the end", newFolderAt(t, 1<<20), []string{"new"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := Open(t)
			before := CrowdedAggregate(t, 2000)
			current, err := before.Tree()
			require.NoError(t, err)
			created, err := tc.insert(current)
			require.NoError(t, err)

			require.NoError(t, f.Project(t, before, before.WithTree(created), 2))

			assert.Equal(t, tc.wrote, targetsOf(t, f.Facts(t)))
		})
	}
}

func targetsOf(
	t *testing.T,
	facts []string,
) (
	targets []string,
) {
	t.Helper()
	for _, fact := range facts {
		var envelope journal.Envelope
		require.NoError(t, json.Unmarshal([]byte(fact), &envelope))
		targets = append(targets, envelope.Target)
	}
	return targets
}

func newThreadAt(
	index int,
) func(
	domaintree.Tree,
) (
	domaintree.Tree,
	error,
) {
	return func(
		current domaintree.Tree,
	) (
		domaintree.Tree,
		error,
	) {
		return current.InsertThread("new", folder.Placement{}, index)
	}
}

func newFolderAt(
	t *testing.T,
	index int,
) func(
	domaintree.Tree,
) (
	domaintree.Tree,
	error,
) {
	t.Helper()
	created := UserFolder(t, "new")
	return func(
		current domaintree.Tree,
	) (
		domaintree.Tree,
		error,
	) {
		return current.InsertFolder(created, index)
	}
}
