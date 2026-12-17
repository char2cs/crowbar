package migrate

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecord_JSONKeysArePinned(t *testing.T) {
	full := record{
		V: 1, Kind: "backup", At: ledgerEpoch(), Run: "r1", Version: "v",
		From: intPtr(0), To: intPtr(1), Pending: []int{1}, Step: 1, Name: "a", Phase: "pre-open",
		Key: "k", Counts: Counts{"n": 1}, Outcome: "applied", Error: "e", Path: "/p", Bytes: 1,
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
