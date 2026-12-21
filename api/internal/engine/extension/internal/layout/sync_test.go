package layout_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

func TestFillAndSync(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	file, err := os.Create(path)
	require.NoError(t, err)

	require.NoError(t, layout.FillAndSync(file, []byte("payload")))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "payload", string(got))
	require.Error(t, file.Close(), "the file is closed by FillAndSync")
}

func TestSyncDir(t *testing.T) {
	tests := []struct {
		name    string
		dir     func(t *testing.T) string
		wantErr bool
	}{
		{name: "existing directory", dir: func(t *testing.T) string {
			t.Helper()
			return t.TempDir()
		}},
		{name: "missing directory", dir: func(t *testing.T) string {
			t.Helper()
			return filepath.Join(t.TempDir(), "gone")
		}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := layout.SyncDir(tt.dir(t))

			require.Equal(t, tt.wantErr, err != nil)
		})
	}
}
