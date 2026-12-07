package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
)

func TestStat(t *testing.T) {
	fx := newFixture(t)
	writeSpaceFile(t, fx, "file", "abc")
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "dir"), 0o755))
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	tests := []struct {
		name     string
		wantKind fs.Kind
	}{
		{name: "file", wantKind: fs.KindFile},
		{name: "dir", wantKind: fs.KindDir},
		{name: "link", wantKind: fs.KindSymlink},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fx.files.Stat(fx.scope, filepath.Join(fx.space, tt.name))
			require.NoError(t, err)
			require.Equal(t, tt.name, got.Name)
			require.Equal(t, tt.wantKind, got.Kind)
			require.False(t, got.ModTime.IsZero())
		})
	}
}

func TestStatSize(t *testing.T) {
	fx := newFixture(t)
	path := writeSpaceFile(t, fx, "file", "abc")
	got, err := fx.files.Stat(fx.scope, path)
	require.NoError(t, err)
	require.Equal(t, int64(3), got.Size)
}

func TestStatMissing(t *testing.T) {
	fx := newFixture(t)
	_, err := fx.files.Stat(fx.scope, filepath.Join(fx.space, "absent"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
