package viewdb

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestViewDBPath(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.Equal(t, filepath.Join(h.State(), File), Path(h))
}

func TestCloseDB(t *testing.T) {
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), File))
	require.NoError(t, err)

	require.NoError(t, Close(db))
}

func TestPresent(t *testing.T) {
	tests := map[string]struct {
		write bool
		want  bool
	}{
		"absent":  {write: false, want: false},
		"present": {write: true, want: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			if tt.write {
				testutil.WriteFile(t, h, "state/"+File, "rows")
			}

			got, err := Present(h)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
