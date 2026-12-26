package ledger_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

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

func TestDiffThreads(t *testing.T) {
	tests := []struct {
		name   string
		before ledger.Aggregate
		after  ledger.Aggregate
		want   []ledger.ThreadMove
	}{
		{
			name:   "a folder change is one move",
			before: holding(placed("t1", "a", "", 0)),
			after:  holding(placed("t1", "b", "", 0)),
			want:   []ledger.ThreadMove{{Thread: "t1", From: "a", To: "b"}},
		},
		{"a reorder", holding(placed("t1", "a", "", 0)), holding(placed("t1", "a", "", 1)), nil},
		{"a new parent thread", holding(placed("t1", "a", "", 0)), holding(placed("t1", "a", "t2", 0)), nil},
		{"a new placement", holding(), holding(placed("t1", "a", "", 0)), nil},
		{"a dropped placement", holding(placed("t1", "a", "", 0)), holding(), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ledger.DiffThreads(tc.before, tc.after))
		})
	}
}

func TestAppendThreadMoves(t *testing.T) {
	tests := []moveBytesCase{
		{name: "in a space", space: TestSpace, want: `{"id":"space-1/7/t1","name":"thread.moved","target":"t1","space":"space-1","payload":{"thread":"t1","from":"a","to":"b"}}`},
		{name: "an empty space is still written", want: `{"id":"/7/t1","name":"thread.moved","target":"t1","space":"","payload":{"thread":"t1","from":"a","to":"b"}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type moveBytesCase struct {
	name  string
	space string
	want  string
}

func (c moveBytesCase) check(t *testing.T) {
	f := Open(t)
	ctx := context.Background()

	require.NoError(t, f.Events.Atomically(ctx, func(tx models.Tx) error {
		return ledger.AppendThreadMoves(ctx, tx, c.space, 7, []ledger.ThreadMove{{Thread: "t1", From: "a", To: "b"}})
	}))

	assert.Equal(t, []string{c.want}, f.Facts(t))
}
