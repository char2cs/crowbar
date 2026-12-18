package ledger

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
)

func TestRecord_JSONKeysArePinned(t *testing.T) {
	full := Record{
		V: 1, Kind: "backup", At: ledgerEpoch(), Run: "r1", Version: "v",
		From: intPtr(0), To: intPtr(1), Pending: []int{1}, Step: 1, Name: "a", Phase: "pre-open",
		Key: "k", Counts: count.Counts{"n": 1}, Outcome: "applied", Error: "e", Path: "/p", Bytes: 1,
	}

	raw, err := json.Marshal(full)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))

	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	assert.ElementsMatch(t, []string{
		"v", "kind", "at", "run", "version", "layout_from", "layout_to", "pending",
		"step", "name", "phase", "key", "counts", "outcome", "error", "path", "bytes",
	}, keys)
}

func TestRecord_DetachedSharesNothingWithTheOriginal(t *testing.T) {
	from := 1
	original := Record{Counts: count.Counts{"n": 1}, Pending: []int{1}, From: &from}

	copied := original.Detached()
	original.Counts["n"], original.Pending[0], *original.From = 9, 9, 9

	assert.Equal(t, count.Counts{"n": 1}, copied.Counts)
	assert.Equal(t, []int{1}, copied.Pending)
	assert.Equal(t, 1, *copied.From)
	assert.Nil(t, copied.To)
}

func TestRecord_IsCheckpointOfAndIsNoteOf(t *testing.T) {
	checkpoint := Record{Kind: KindCheckpoint, Step: 1, Name: "a"}
	note := Record{Kind: KindNote, Step: 1, Name: "a"}

	assert.True(t, checkpoint.IsCheckpointOf(1, "a"))
	assert.False(t, checkpoint.IsCheckpointOf(2, "a"))
	assert.False(t, note.IsCheckpointOf(1, "a"))
	assert.True(t, note.IsNoteOf(1, "a"))
	assert.False(t, note.IsNoteOf(1, "b"))
}

func TestLayoutOf(t *testing.T) {
	three := 3

	assert.Zero(t, LayoutOf(nil))
	assert.Equal(t, 3, LayoutOf(&three))
}
