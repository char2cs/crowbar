package manifest_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const gitManifestPath = "testdata/git.yaml"

type rejection struct {
	name        string
	old         string
	replacement string
	key         string
}

func gitManifest(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(gitManifestPath)
	require.NoError(t, err)
	return string(data)
}

func edited(
	t *testing.T,
	old string,
	replacement string,
) []byte {
	t.Helper()
	base := gitManifest(t)
	require.Contains(t, base, old)
	return []byte(strings.Replace(base, old, replacement, 1))
}

func requireRejections(
	t *testing.T,
	cases []rejection,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := manifest.Parse(edited(t, tc.old, tc.replacement))
			require.ErrorIs(t, err, manifest.ErrBadPackage)
			var bad manifest.BadPackage
			require.ErrorAs(t, err, &bad)
			assert.Equal(t, tc.key, bad.Key)
		})
	}
}

func TestParse_TheSampleExtensionsOfTheTestKit(t *testing.T) {
	samples := filepath.Join("..", "..", "..", "..", "..", "..", "tests", "extkit", "testdata")
	for _, name := range []string{"consumer", "panel", "provider", "workflow"} {
		t.Run(name, func(t *testing.T) {
			_, err := manifest.Parse(packedManifest(t, filepath.Join(samples, name)))
			require.NoError(t, err)
		})
	}
}

func packedManifest(
	t *testing.T,
	dir string,
) []byte {
	t.Helper()
	packed, err := os.ReadFile(filepath.Join(dir, "crowbar.extension.yaml"))
	require.NoError(t, err)
	files := []string{"extension.wasm"}
	for _, pattern := range []string{"events/*", "interfaces/*", "tools/*", "ui/*"} {
		found, err := fs.Glob(os.DirFS(dir), pattern)
		require.NoError(t, err)
		files = append(files, found...)
	}
	packed = append(packed, "files:\n"...)
	for _, file := range files {
		packed = append(packed, "  "+file+": "+strings.Repeat("0", 64)+"\n"...)
	}
	return packed
}

func TestParse_GitManifest(t *testing.T) {
	parsed, err := manifest.Parse([]byte(gitManifest(t)))

	require.NoError(t, err)
	assert.Equal(t, "git", parsed.ID)
	assert.Equal(t, "crowbar:extension/extension@1.0.0", parsed.World)
	assert.Len(t, parsed.Contributes.Tools, 8)
	assert.Len(t, parsed.Contributes.Actions, 9)
	assert.Len(t, parsed.Schedule, 3)
	assert.Equal(t, "read-write", parsed.Grants.FS)
	assert.True(t, parsed.Grants.MCP)
	assert.Equal(t, "git", parsed.Grants.Process["git"].Program)
}

func TestParse_ErrorClasses(t *testing.T) {
	_, bad := manifest.Parse([]byte(""))
	_, newer := manifest.Parse(edited(t, "manifest: 1", "manifest: 2"))

	require.ErrorIs(t, bad, manifest.ErrBadPackage)
	require.NotErrorIs(t, bad, manifest.ErrNeedsNewer)
	require.ErrorIs(t, newer, manifest.ErrNeedsNewer)
	require.NotErrorIs(t, newer, manifest.ErrBadPackage)
}

func FuzzParse(f *testing.F) {
	data, err := os.ReadFile(gitManifestPath)
	require.NoError(f, err)
	f.Add(data)
	f.Add([]byte(""))
	f.Add([]byte("manifest: 2\nbogus: 1"))
	f.Fuzz(requireClassifiedOutcome)
}

func requireClassifiedOutcome(
	t *testing.T,
	input []byte,
) {
	_, err := manifest.Parse(input)
	if err == nil {
		return
	}
	isManifestError := errors.Is(err, manifest.ErrBadPackage) || errors.Is(err, manifest.ErrNeedsNewer)
	assert.True(t, isManifestError, err.Error())
}

func TestInterfaceFile(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		want      string
	}{
		{"a versioned reference", "crowbar:forge/hosting@1.0.0", "interfaces/hosting.json"},
		{"another interface", "crowbar:vcs/branches@2.1.0", "interfaces/branches.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, manifest.InterfaceFile(tt.reference))
		})
	}
}
