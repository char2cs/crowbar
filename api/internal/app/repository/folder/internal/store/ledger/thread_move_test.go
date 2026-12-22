package ledger_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
