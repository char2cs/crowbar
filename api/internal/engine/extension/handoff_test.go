package extension_test

import (
	"context"
	"encoding/json"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

var _ migration.HandoffStore = (*extension.Handoff)(nil)

func TestHandoff_PutKeepsEntriesPerOwner(t *testing.T) {
	tests := []struct {
		name string
		puts map[string][]byte
	}{
		{"one key", map[string][]byte{"locks/": []byte("a")}},
		{"several keys", map[string][]byte{"locks/": []byte("a"), "review/": []byte("b"), "move/t-1": []byte("c")}},
		{"move key", map[string][]byte{"move/t-1": []byte("second")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := newMemory(recordOwner)
			handoff := extension.NewHandoff(extension.Stores{Migration: records}, domainextension.ID("git"))
			putAll(t, handoff, tc.puts)

			record, err := records.FindByKey(context.Background(), "git")
			require.NoError(t, err)
			require.NotNil(t, record)
			var kept map[string][]byte
			require.NoError(t, json.Unmarshal(record.Entries, &kept))
			require.Equal(t, tc.puts, kept)
		})
	}
}

func TestHandoff_PutLatestValueWins(t *testing.T) {
	records := newMemory(recordOwner)
	handoff := extension.NewHandoff(extension.Stores{Migration: records}, domainextension.ID("git"))
	require.NoError(t, handoff.Put(context.Background(), "k", []byte("one")))
	require.NoError(t, handoff.Put(context.Background(), "k", []byte("two")))

	record, err := records.FindByKey(context.Background(), "git")
	require.NoError(t, err)
	var kept map[string][]byte
	require.NoError(t, json.Unmarshal(record.Entries, &kept))
	require.Equal(t, map[string][]byte{"k": []byte("two")}, kept)
}

func putAll(
	t *testing.T,
	handoff *extension.Handoff,
	puts map[string][]byte,
) {
	t.Helper()
	for key, value := range puts {
		require.NoError(t, handoff.Put(context.Background(), key, value))
	}
}

func recordOwner(item extension.MigrationRecord) string {
	return item.Extension
}
