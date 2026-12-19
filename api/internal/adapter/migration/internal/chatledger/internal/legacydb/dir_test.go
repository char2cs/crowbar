package legacydb_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
)

func TestReadDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a"), nil, 0o600))

	tests := map[string]struct {
		dir     string
		entries int
	}{
		"missing":  {dir: filepath.Join(dir, "none"), entries: 0},
		"existing": {dir: dir, entries: 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := legacydb.ReadDir(tt.dir)

			require.NoError(t, err)
			assert.Len(t, got, tt.entries)
		})
	}
}
