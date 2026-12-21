package panel_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/panel"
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

type testCheckAttachmentsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckAttachments(t *testing.T) {
	tests := []testCheckAttachmentsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"missing id", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []document.AttachmentType{{Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}}
		}, "attachment-types[0].id"},
		{"no mime types", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []document.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status"}}
		}, "mime"},
		{"mime without a slash", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []document.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"text"}}}
		}, "mime"},
		{"repeated id", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []document.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}, {ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}}
		}, "attachment-types"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckAttachmentsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := panel.CheckAttachments(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
