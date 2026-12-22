package ledger_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
)

func TestDiffPlacements(t *testing.T) {
	tests := []struct {
		name   string
		before ledger.Aggregate
		after  ledger.Aggregate
		want   []record.PlacementRecord
	}{
		{
			name:   "a swap shifts both threads",
			before: holding(placed("t1", "a", "", 0), placed("t2", "a", "", 1)),
			after:  holding(placed("t1", "a", "", 1), placed("t2", "a", "", 0)),
			want:   []record.PlacementRecord{placed("t1", "a", "", 1), placed("t2", "a", "", 0)},
		},
		{
			name:   "a new parent thread",
			before: holding(placed("t1", "a", "", 0)),
			after:  holding(placed("t1", "a", "t2", 0)),
			want:   []record.PlacementRecord{placed("t1", "a", "t2", 0)},
		},
		{"a folder change is a move, not a placement", holding(placed("t1", "a", "", 0)), holding(placed("t1", "b", "", 1)), nil},
		{"an untouched row", holding(placed("t1", "a", "", 0)), holding(placed("t1", "a", "", 0)), nil},
		{"a new placement", holding(), holding(placed("t1", "a", "", 0)), nil},
		{"a dropped placement", holding(placed("t1", "a", "", 0)), holding(), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ledger.DiffPlacements(tc.before, tc.after))
		})
	}
}

func TestAppendThreadPlacements(t *testing.T) {
	tests := []placementBytesCase{
		{name: "in a space", space: TestSpace, want: `{"id":"space-1/7/t1","name":"thread.placed","target":"t1","space":"space-1","payload":{"thread":"t1","folder":"a","parent":"t2","order":1}}`},
		{name: "an empty space is still written", want: `{"id":"/7/t1","name":"thread.placed","target":"t1","space":"","payload":{"thread":"t1","folder":"a","parent":"t2","order":1}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type placementBytesCase struct {
	name  string
	space string
	want  string
}

func (c placementBytesCase) check(t *testing.T) {
	f := Open(t)
	ctx := context.Background()

	require.NoError(t, f.Events.Atomically(ctx, func(tx models.Tx) error {
		return ledger.AppendThreadPlacements(ctx, tx, c.space, 7, []record.PlacementRecord{placed("t1", "a", "t2", 1)})
	}))

	assert.Equal(t, []string{c.want}, f.Facts(t))
}

func TestProject_ASwapWritesOnePlacementFactPerThreadAndNoMove(t *testing.T) {
	f := Open(t)
	before := holding(placed("t1", "a", "", 0), placed("t2", "a", "", 1))
	after := holding(placed("t1", "a", "", 1), placed("t2", "a", "", 0))

	require.NoError(t, f.Project(t, before, after, 3))

	assert.Equal(t, []string{"thread.placed", "thread.placed"}, factNames(t, f))
	var got struct {
		ID     string
		Target string
		Space  string
	}
	require.NoError(t, json.Unmarshal([]byte(f.Facts(t)[0]), &got))
	assert.Equal(t, "space-1/3/t1", got.ID)
	assert.Equal(t, "t1", got.Target)
	assert.Equal(t, TestSpace, got.Space)
	assert.JSONEq(t, `{"thread":"t1","folder":"a","parent":"","order":1}`, payloadOf(t, f.Facts(t)[0]))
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
