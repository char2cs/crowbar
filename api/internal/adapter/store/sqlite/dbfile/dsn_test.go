package dbfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/dbfile"
)

func TestDSN_AppendsToAnExistingQuery(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		want string
	}{
		{"no query", "a.db", "a.db?_pragma=synchronous(NORMAL)"},
		{"existing query", "a.db?mode=ro", "a.db?mode=ro&_pragma=synchronous(NORMAL)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, dbfile.DSN(tc.path))
		})
	}
}

func TestReadOnlyDSN_PicksImmutableUnlessAWalHoldsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")

	assert.Equal(t, "file://"+path+"?immutable=1", dbfile.ReadOnlyDSN(path))

	require.NoError(t, os.WriteFile(path+"-wal", nil, 0o600))
	assert.Equal(t, "file://"+path+"?immutable=1", dbfile.ReadOnlyDSN(path))

	require.NoError(t, os.WriteFile(path+"-wal", []byte("x"), 0o600))
	assert.Equal(t, "file://"+path+"?mode=ro", dbfile.ReadOnlyDSN(path))
}
