package page_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
)

type testCheckAttachmentsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckAttachments(t *testing.T) {
	tests := []testCheckAttachmentsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"missing id", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []page.AttachmentType{{Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}}
		}, "attachment-types[0].id"},
		{"no mime types", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []page.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status"}}
		}, "mime"},
		{"mime without a slash", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []page.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"text"}}}
		}, "mime"},
		{"repeated id", func(m *document.Manifest) {
			m.Contributes.AttachmentTypes = []page.AttachmentType{{ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}, {ID: "x", Title: "T", Icon: "i", Open: "git.status", Mime: []string{"a/b"}}}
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

	err := page.CheckAttachments(parsed.Contributes.AttachmentTypes)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
