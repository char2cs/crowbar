package fs_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func TestWriteCreates(t *testing.T) {
	fx := newFixture(t)
	path := filepath.Join(fx.space, "file.txt")
	require.NoError(t, fx.files.Write(fx.scope, path, []byte("new")))
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "new", string(got))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}

func TestWriteReplaces(t *testing.T) {
	tests := []struct {
		name string
		mode os.FileMode
		data string
	}{
		{name: "keeps a private mode", mode: 0o600, data: "new"},
		{name: "keeps a shared mode", mode: 0o664, data: "new"},
		{name: "replaces with empty", mode: 0o644, data: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			path := writeSpaceFile(t, fx, "file.txt", "old content")
			require.NoError(t, os.Chmod(path, tt.mode))
			require.NoError(t, fx.files.Write(fx.scope, path, []byte(tt.data)))
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, tt.data, string(got))
			info, err := os.Stat(path)
			require.NoError(t, err)
			require.Equal(t, tt.mode, info.Mode().Perm())
			entries, err := os.ReadDir(fx.space)
			require.NoError(t, err)
			require.Len(t, entries, 1)
		})
	}
}

func TestWriteRefusals(t *testing.T) {
	fx := newFixture(t)
	secretDir := filepath.Join(fx.home, ".ssh")
	require.NoError(t, os.MkdirAll(secretDir, 0o755))
	require.NoError(t, os.Symlink(secretDir, filepath.Join(fx.space, "dir-link")))
	tests := []struct {
		name string
		path string
	}{
		{name: "missing parent", path: filepath.Join(fx.space, "absent", "file")},
		{name: "through a link out of the root", path: filepath.Join(fx.space, "dir-link", "id")},
		{name: "outside the roots", path: filepath.Join(fx.home, "file")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, fx.files.Write(fx.scope, tt.path, []byte("x")))
		})
	}
	entries, err := os.ReadDir(secretDir)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestMkdir(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "existing"), 0o755))
	tests := []struct {
		name string
		path string
	}{
		{name: "single", path: filepath.Join(fx.space, "a")},
		{name: "nested", path: filepath.Join(fx.space, "b", "c", "d")},
		{name: "existing", path: filepath.Join(fx.space, "existing")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, fx.files.Mkdir(fx.scope, tt.path))
			info, err := os.Stat(tt.path)
			require.NoError(t, err)
			require.True(t, info.IsDir())
		})
	}
}

func TestMkdirRefusals(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	tests := []struct {
		name string
		path string
	}{
		{name: "outside", path: filepath.Join(fx.home, "e")},
		{name: "through a link out", path: filepath.Join(fx.space, "link", "f")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, fx.files.Mkdir(fx.scope, tt.path))
		})
	}
	entries, err := os.ReadDir(fx.home)
	require.NoError(t, err)
	require.Empty(t, entries)
}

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
		depth  tree.Depth
	}{
		{name: "single file", target: "dir/file", depth: tree.DepthSingle},
		{name: "single empty directory", target: "empty", depth: tree.DepthSingle},
		{name: "tree", target: "dir", depth: tree.DepthTree},
		{name: "tree of a missing path", target: "absent", depth: tree.DepthTree},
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
		depth   tree.Depth
		wantErr error
	}{
		{name: "single non-empty directory", target: "dir", depth: tree.DepthSingle, wantErr: syscall.ENOTEMPTY},
		{name: "unknown depth", target: "dir/file", depth: tree.Depth(9), wantErr: argument.ErrInvalidDepth},
		{name: "the root itself", target: ".", depth: tree.DepthTree, wantErr: rejection.ErrRootItself},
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
	require.Error(t, fx.files.Remove(fx.scope, filepath.Join(fx.space, "link", "file"), tree.DepthSingle))
	require.NoError(t, fx.files.Remove(fx.scope, filepath.Join(fx.space, "link"), tree.DepthTree))
	_, err := os.Stat(filepath.Join(outside, "file"))
	require.NoError(t, err)
}

func TestRename(t *testing.T) {
	fx := newFixture(t)
	path := writeSpaceFile(t, fx, "a", "x")
	destination := filepath.Join(fx.space, "b")
	require.NoError(t, fx.files.Rename(fx.scope, path, destination))
	_, err := os.Stat(path)
	require.ErrorIs(t, err, os.ErrNotExist)
	got, err := os.ReadFile(destination)
	require.NoError(t, err)
	require.Equal(t, "x", string(got))
}

func TestRenameRefusals(t *testing.T) {
	fx := newFixture(t)
	allocated := filepath.Join(fx.home, ".crowbar", "spaces", "s", "ext")
	require.NoError(t, os.MkdirAll(allocated, 0o755))
	scope := tree.Scope{Space: fx.space, Allocated: []string{allocated}}
	source := writeSpaceFile(t, fx, "a", "x")
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr error
	}{
		{name: "across roots", from: source, to: filepath.Join(allocated, "b"), wantErr: rejection.ErrCrossRoot},
		{name: "source outside", from: filepath.Join(fx.home, "x"), to: filepath.Join(fx.space, "y"), wantErr: rejection.ErrPathOutsideRoots},
		{name: "destination outside", from: source, to: filepath.Join(fx.home, "y"), wantErr: rejection.ErrPathOutsideRoots},
		{name: "relative", from: "b", to: "c", wantErr: rejection.ErrPathNotAbsolute},
		{name: "missing source", from: filepath.Join(fx.space, "absent"), to: filepath.Join(fx.space, "z"), wantErr: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, fx.files.Rename(scope, tt.from, tt.to), tt.wantErr)
		})
	}
}

func TestRenameThroughLinkOut(t *testing.T) {
	fx := newFixture(t)
	source := writeSpaceFile(t, fx, "a", "x")
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	require.Error(t, fx.files.Rename(fx.scope, source, filepath.Join(fx.space, "link", "a")))
	_, err := os.Stat(filepath.Join(fx.home, "a"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
