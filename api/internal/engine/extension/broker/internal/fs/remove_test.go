package fs_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func seedTree(
	t *testing.T,
	fx fixture,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(fx.space, "dir"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "empty"), 0o755))
	writeSpaceFile(t, fx, "dir/file", "x")
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name   string
		target string
		depth  brokermodel.Depth
	}{
		{name: "single file", target: "dir/file", depth: brokermodel.DepthSingle},
		{name: "single empty directory", target: "empty", depth: brokermodel.DepthSingle},
		{name: "tree", target: "dir", depth: brokermodel.DepthTree},
		{name: "tree of a missing path", target: "absent", depth: brokermodel.DepthTree},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			seedTree(t, fx)
			path := filepath.Join(fx.space, tt.target)
			require.NoError(t, fx.files.Remove(fx.scope, path, tt.depth))
			_, err := os.Lstat(path)
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}

func TestRemoveRefusals(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		depth   brokermodel.Depth
		wantErr error
	}{
		{name: "single non-empty directory", target: "dir", depth: brokermodel.DepthSingle, wantErr: syscall.ENOTEMPTY},
		{name: "unknown depth", target: "dir/file", depth: brokermodel.Depth(9), wantErr: rejection.ErrInvalidDepth},
		{name: "the root itself", target: ".", depth: brokermodel.DepthTree, wantErr: rejection.ErrRootItself},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			seedTree(t, fx)
			path := filepath.Join(fx.space, tt.target)
			require.ErrorIs(t, fx.files.Remove(fx.scope, path, tt.depth), tt.wantErr)
			_, err := os.Lstat(path)
			require.NoError(t, err)
		})
	}
}

func TestRemoveLeavesLinkTargetsAlone(t *testing.T) {
	fx := newFixture(t)
	outside := filepath.Join(fx.home, "keep")
	require.NoError(t, os.MkdirAll(outside, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(outside, "file"), []byte("x"), 0o644))
	require.NoError(t, os.Symlink(outside, filepath.Join(fx.space, "link")))
	require.Error(t, fx.files.Remove(fx.scope, filepath.Join(fx.space, "link", "file"), brokermodel.DepthSingle))
	require.NoError(t, fx.files.Remove(fx.scope, filepath.Join(fx.space, "link"), brokermodel.DepthTree))
	_, err := os.Stat(filepath.Join(outside, "file"))
	require.NoError(t, err)
}
