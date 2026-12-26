package fs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

type files struct {
	fs.Reader
	fs.Writer
	fs.Remover
}

type fixture struct {
	files files
	home  string
	space string
	scope tree.Scope
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	home := filepath.Join(base, "home")
	space := filepath.Join(base, "space")
	require.NoError(t, os.MkdirAll(home, 0o755))
	require.NoError(t, os.MkdirAll(space, 0o755))
	reader, writer, remover, err := fs.New(home)
	require.NoError(t, err)
	return fixture{files: files{Reader: reader, Writer: writer, Remover: remover}, home: home, space: space, scope: tree.Scope{Space: space}}
}

func TestNew(t *testing.T) {
	_, _, _, err := fs.New(t.TempDir())
	require.NoError(t, err)
}

func TestNewMissingHome(t *testing.T) {
	_, _, _, err := fs.New(filepath.Join(t.TempDir(), "absent"))
	require.Error(t, err)
}

func seedHome(
	t *testing.T,
	home string,
) {
	t.Helper()
	for _, dir := range []string{".crowbar/x", ".crowbar/spaces/s/ext", ".ssh/x", ".gnupg", ".aws", ".config/gh"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, dir), 0o755))
	}
}

func TestResolve(t *testing.T) {
	tests := []struct {
		name  string
		scope func(fx fixture) tree.Scope
		path  func(fx fixture) string
		want  error
	}{
		{
			name:  "inside the space",
			scope: func(fx fixture) tree.Scope { return fx.scope },
			path:  func(fx fixture) string { return fx.space },
		},
		{
			name:  "relative path",
			scope: func(fx fixture) tree.Scope { return fx.scope },
			path:  func(fixture) string { return "a/b" },
			want:  rejection.ErrPathNotAbsolute,
		},
		{
			name:  "outside every root",
			scope: func(fx fixture) tree.Scope { return fx.scope },
			path:  func(fx fixture) string { return fx.home },
			want:  rejection.ErrPathOutsideRoots,
		},
		{
			name:  "dot dot leaving the space",
			scope: func(fx fixture) tree.Scope { return fx.scope },
			path:  func(fx fixture) string { return fx.space + "/../home" },
			want:  rejection.ErrPathOutsideRoots,
		},
		{
			name:  "space is the home",
			scope: func(fx fixture) tree.Scope { return tree.Scope{Space: fx.home} },
			path:  func(fx fixture) string { return fx.home },
			want:  rejection.ErrRootRefused,
		},
		{
			name:  "space is the filesystem root",
			scope: func(fx fixture) tree.Scope { return tree.Scope{Space: "/"} },
			path:  func(fx fixture) string { return fx.space },
			want:  rejection.ErrRootRefused,
		},
		{
			name:  "space is an ancestor of the home",
			scope: func(fx fixture) tree.Scope { return tree.Scope{Space: filepath.Dir(fx.home)} },
			path:  func(fx fixture) string { return fx.space },
			want:  rejection.ErrRootRefused,
		},
		{
			name: "space under the crowbar directory",
			scope: func(fx fixture) tree.Scope {
				return tree.Scope{Space: filepath.Join(fx.home, ".crowbar", "x")}
			},
			path: func(fx fixture) string { return filepath.Join(fx.home, ".crowbar", "x") },
			want: rejection.ErrPathDenied,
		},
		{
			name: "space under ssh",
			scope: func(fx fixture) tree.Scope {
				return tree.Scope{Space: filepath.Join(fx.home, ".ssh", "x")}
			},
			path: func(fx fixture) string { return filepath.Join(fx.home, ".ssh", "x", "key") },
			want: rejection.ErrPathDenied,
		},
		{
			name:  "space under gnupg",
			scope: func(fx fixture) tree.Scope { return tree.Scope{Space: filepath.Join(fx.home, ".gnupg")} },
			path:  func(fx fixture) string { return filepath.Join(fx.home, ".gnupg") },
			want:  rejection.ErrPathDenied,
		},
		{
			name:  "space under aws",
			scope: func(fx fixture) tree.Scope { return tree.Scope{Space: filepath.Join(fx.home, ".aws")} },
			path:  func(fx fixture) string { return filepath.Join(fx.home, ".aws") },
			want:  rejection.ErrPathDenied,
		},
		{
			name: "space under the cli config",
			scope: func(fx fixture) tree.Scope {
				return tree.Scope{Space: filepath.Join(fx.home, ".config", "gh")}
			},
			path: func(fx fixture) string { return filepath.Join(fx.home, ".config", "gh") },
			want: rejection.ErrPathDenied,
		},
		{
			name: "allocated directory under the crowbar directory",
			scope: func(fx fixture) tree.Scope {
				return tree.Scope{Allocated: []string{filepath.Join(fx.home, ".crowbar", "spaces", "s", "ext")}}
			},
			path: func(fx fixture) string { return filepath.Join(fx.home, ".crowbar", "spaces", "s", "ext") },
		},
		{
			name: "allocated directory beside a refused space",
			scope: func(fx fixture) tree.Scope {
				return tree.Scope{Space: fx.home, Allocated: []string{fx.space}}
			},
			path: func(fx fixture) string { return fx.space },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			seedHome(t, fx.home)
			_, err := fx.files.Stat(tt.scope(fx), tt.path(fx))
			require.ErrorIs(t, err, tt.want)
		})
	}
}

func FuzzResolve(f *testing.F) {
	base, err := filepath.EvalSymlinks(f.TempDir())
	require.NoError(f, err)
	home := filepath.Join(base, "home")
	space := filepath.Join(base, "space")
	require.NoError(f, os.MkdirAll(filepath.Join(home, ".ssh"), 0o755))
	require.NoError(f, os.MkdirAll(space, 0o755))
	require.NoError(f, os.Symlink(filepath.Join(home, ".ssh"), filepath.Join(space, "link")))
	reader, _, _, err := fs.New(home)
	require.NoError(f, err)
	scope := tree.Scope{Space: space}
	for _, seed := range []string{"", "/", "a", "../..", "/link", "/link/x", "/../home/.ssh", "/a/../../home", "/\x00", "//", "/./."} {
		f.Add(seed)
	}
	f.Fuzz(func(
		t *testing.T,
		suffix string,
	) {
		path := space + "/" + suffix
		if _, statErr := reader.Stat(scope, path); statErr != nil {
			return
		}
		cleaned := filepath.Clean(path)
		require.True(t, cleaned == space || strings.HasPrefix(cleaned, space+"/"), cleaned)
		require.False(t, strings.HasPrefix(cleaned, filepath.Join(home, ".ssh")), cleaned)
	})
}
