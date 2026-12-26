package icon_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func TestStoreWritesTheIconAndItsDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "icon.png")

	require.NoError(t, icon.Store(path, pngBytes()))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, pngBytes(), got)
}

func TestStoreFailsWhenTheDirectoryIsAFile(t *testing.T) {
	blocker := fixturePath(t, []byte("x"))

	require.Error(t, icon.Store(filepath.Join(blocker, "icon.png"), pngBytes()))
}

func TestRemoveDeletesTheIconAndIgnoresMissing(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "existing icon is removed", data: pngBytes()},
		{name: "missing icon is a no-op"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := fixturePath(t, tt.data)

			icon.Remove(context.Background(), path)

			_, err := os.Stat(path)
			require.True(t, os.IsNotExist(err))
		})
	}
}
