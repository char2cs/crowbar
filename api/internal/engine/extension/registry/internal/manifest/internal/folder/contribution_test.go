package folder_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func valid(
	t *testing.T,
) (
	parsed document.Manifest,
) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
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

type testCheckFoldersCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckFolders(t *testing.T) {
	tests := []testCheckFoldersCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"icon source without a label", func(m *document.Manifest) { m.Contributes.Folders.IconSources[0].Label = "" }, "icon-sources[0].label"},
		{"repeated icon source", func(m *document.Manifest) {
			m.Contributes.Folders.IconSources = append(m.Contributes.Folders.IconSources, m.Contributes.Folders.IconSources[0])
		}, "icon-sources"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckFoldersCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := folder.Check(parsed.Contributes.Folders)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
