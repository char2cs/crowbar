package migrationhost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
)

func TestMigrationWriterPutsForItsOwner(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "lock override record", key: "lock/ws-1", value: `{"lockOverride":true}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewMigrationStore(newMemoryRecords())

			require.NoError(t, store.Writer(owner).Put(context.Background(), tt.key, []byte(tt.value)))

			got, err := store.Read(context.Background(), owner)
			require.NoError(t, err)
			require.Equal(t, map[string][]byte{tt.key: []byte(tt.value)}, got)
		})
	}
}
