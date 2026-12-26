package document_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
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

type testCheckReferencesCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckReferences(t *testing.T) {
	tests := []testCheckReferencesCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"rename that is not declared", func(m *document.Manifest) { m.Contributes.Folders.Rename = "git.missing" }, "folders.rename"},
		{"remove that is not declared", func(m *document.Manifest) { m.Contributes.Folders.Remove = "git.missing" }, "folders.remove"},
		{"on-close that is not declared", func(m *document.Manifest) { m.Contributes.Actions[2].Opens.OnClose = "git.missing" }, "on-close"},
		{"attachment open that is not declared", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []page.AttachmentType{{ID: "x", Open: "git.missing"}}
		}, "attachment-types[0].open"},
		{"repeated action id", func(m *document.Manifest) { m.Contributes.Handlers = append(m.Contributes.Handlers, "git.detach") }, "contributes.actions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckReferencesCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := document.CheckReferences(parsed.Contributes)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
