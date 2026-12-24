package safepath_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func TestResolve_AllowsInWorkspacePaths(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name string
		rel  string
	}{
		{name: "root itself", rel: ""},
		{name: "top-level file", rel: "file.txt"},
		{name: "nested file", rel: "a/b/c.txt"},
		{name: "dot-prefixed file", rel: ".gitignore"},
		{name: "single dot", rel: "."},
		{name: "dot path", rel: "./a/b"},
		{name: "new file under missing parent", rel: "does/not/exist/yet.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := safepath.Resolve(root, tc.rel)
			require.NoError(t, err)
			assert.Equal(t, filepath.Join(root, tc.rel), got)
		})
	}
}

func TestResolve_RejectsPathEscape(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		name string
		rel  string
	}{
		{name: "parent traversal", rel: "../../etc/passwd"},
		{name: "single parent", rel: ".."},
		{name: "absolute path", rel: "/etc/passwd"},
		{name: "mid-path escape", rel: "a/../../b"},
		{name: "trailing escape", rel: "a/b/../../../c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := safepath.Resolve(root, tc.rel)
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
}

func symlinkFixture(t *testing.T) (root string) {
	t.Helper()
	outside := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("x"), 0o600))
	root = t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))
	require.NoError(t, os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "escape.txt")))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "real"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "alias")))
	return root
}

func TestResolve_RejectsSymlinkEscape(t *testing.T) {
	root := symlinkFixture(t)
	cases := []struct {
		name string
		rel  string
	}{
		{name: "directory link escapes", rel: "link/secret.txt"},
		{name: "file link escapes", rel: "escape.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := safepath.Resolve(root, tc.rel)
			require.ErrorIs(t, err, safepath.ErrPathEscapesWorkspace)
		})
	}
}

func TestResolve_AllowsSymlinkInsideRoot(t *testing.T) {
	root := symlinkFixture(t)

	got, err := safepath.Resolve(root, "alias/file.txt")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "alias", "file.txt"), got)
}

func requireEntry(
	t *testing.T,
	root string,
	rel string,
	want error,
) {
	t.Helper()
	full, err := safepath.ResolveEntry(root, rel)
	if want != nil {
		require.ErrorIs(t, err, want)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, rel), full)
}

func TestResolveEntry_NamesALinkWithoutFollowingIt(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	root := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))
	cases := []struct {
		name string
		rel  string
		want error
	}{
		{name: "link that points outside", rel: "link"},
		{name: "entry reached through that link", rel: "link/victim", want: safepath.ErrPathEscapesWorkspace},
		{name: "parent traversal", rel: "a/../../b", want: safepath.ErrPathEscapesWorkspace},
		{name: "absolute", rel: "/etc/passwd", want: safepath.ErrPathEscapesWorkspace},
		{name: "the root itself", rel: ".", want: safepath.ErrPathEscapesWorkspace},
		{name: "nothing", rel: "", want: safepath.ErrPathEscapesWorkspace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireEntry(t, root, tc.rel, tc.want)
		})
	}
}
