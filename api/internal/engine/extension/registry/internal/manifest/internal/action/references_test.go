package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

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
			m.Contributes.AttachmentTypes = []document.AttachmentType{{ID: "x", Open: "git.missing"}}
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

	err := action.CheckReferences(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
