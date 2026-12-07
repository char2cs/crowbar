package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"
)

func TestList(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(fx.space, "b.txt"), []byte("12345"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "a"), 0o755))
	require.NoError(t, os.Symlink("b.txt", filepath.Join(fx.space, "c")))
	entries, err := fx.files.List(fx.scope, fx.space)
	require.NoError(t, err)
	require.Len(t, entries, 3)
	require.Equal(t, "a", entries[0].Name)
	require.Equal(t, brokermodel.KindDir, entries[0].Kind)
	require.Equal(t, "b.txt", entries[1].Name)
	require.Equal(t, brokermodel.KindFile, entries[1].Kind)
	require.Equal(t, int64(5), entries[1].Size)
	require.Equal(t, "c", entries[2].Name)
	require.Equal(t, brokermodel.KindSymlink, entries[2].Kind)
}

func TestListRefusals(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(fx.space, "file"), nil, 0o644))
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "out")))
	tests := []struct {
		name string
		path string
	}{
		{name: "a file", path: filepath.Join(fx.space, "file")},
		{name: "missing", path: filepath.Join(fx.space, "absent")},
		{name: "link out of the root", path: filepath.Join(fx.space, "out")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fx.files.List(fx.scope, tt.path)
			require.Error(t, err)
		})
	}
}
