package probe

import (
	"encoding/json"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"
)

type StoredEvent struct {
	Name    string `json:"event_name"`
	Version int64  `json:"version"`
	Schema  int    `json:"schema_version"`
	Patches []struct {
		Op    string          `json:"op"`
		Path  string          `json:"path"`
		Value json.RawMessage `json:"value"`
	} `json:"patches"`
}

func StoredEvents(
	t *testing.T,
	path string,
) (
	events []StoredEvent,
) {
	t.Helper()
	for _, data := range Texts(t, path, "SELECT CAST(data AS TEXT) FROM events ORDER BY aggregate_id, version") {
		var event StoredEvent
		require.NoError(t, json.Unmarshal([]byte(data), &event))
		events = append(events, event)
	}
	return events
}

func PatchedField(
	t *testing.T,
	event StoredEvent,
	path string,
) map[string]json.RawMessage {
	t.Helper()
	for _, patch := range event.Patches {
		if patch.Path != path {
			continue
		}
		var field map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(patch.Value, &field))
		return field
	}
	return nil
}
