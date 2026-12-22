package sqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/dbfile"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func TestDialector(
	t *testing.T,
) {
	path := filepath.Join(t.TempDir(), "d.db")
	tests := []struct {
		name string
		opts []sqlite.Option
	}{
		{name: "plain"},
		{name: "hooked", opts: []sqlite.Option{sqlite.WithCommitHook(func(string) {})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialector, err := sqlite.Dialector(dbfile.DSN(path), tt.opts...)

			require.NoError(t, err)
			require.Equal(t, "sqlite", dialector.Name())
		})
	}
}
