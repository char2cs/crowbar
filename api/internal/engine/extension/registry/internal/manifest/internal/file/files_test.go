package file_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func valid(t *testing.T) document.Manifest {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
	var parsed document.Manifest
	require.NoError(t, yaml.Unmarshal(raw, &parsed))
	return parsed
}

func requireRejected(
	t *testing.T,
	err error,
	key string,
) {
	t.Helper()
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, key)
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name   string
		change func(*document.Manifest)
		key    string
	}{
		{"valid", func(*document.Manifest) {}, ""},
		{"lists the manifest itself", func(m *document.Manifest) { m.Files[file.Filename] = m.Files["extension.wasm"] }, "files"},
		{"unsafe path", func(m *document.Manifest) { m.Files["../x"] = m.Files["extension.wasm"] }, "files"},
		{"bad digest", func(m *document.Manifest) { m.Files["extension.wasm"] = "xyz" }, "files.extension.wasm"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := valid(t)
			tt.change(&parsed)

			err := file.Check(parsed)

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			requireRejected(t, err, tt.key)
		})
	}
}

func TestIsSafePath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"plain", "ui/index.html", true},
		{"empty", "", false},
		{"parent", "..", false},
		{"escapes", "../x", false},
		{"absolute", "/x", false},
		{"unclean", "a//b", false},
		{"backslash", "a\\b", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, file.IsSafePath(tt.path))
		})
	}
}

func TestRequireFile(t *testing.T) {
	parsed := valid(t)

	require.NoError(t, file.RequireFile(parsed, "k", "extension.wasm"))
	requireRejected(t, file.RequireFile(parsed, "k", "missing"), "k")
}

func TestRequireEntry(t *testing.T) {
	tests := []struct {
		name  string
		ui    string
		entry string
		key   string
	}{
		{"an entry under ui", "ui/", "ui/index.html#review", ""},
		{"no ui declared", "", "ui/index.html", "k"},
		{"an entry outside ui", "ui/", "other/index.html", "k"},
		{"an entry that is not listed", "ui/", "ui/missing.html", "k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := valid(t)
			parsed.UI = tt.ui

			err := file.RequireEntry(parsed, "k", tt.entry)

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			requireRejected(t, err, tt.key)
		})
	}
}
