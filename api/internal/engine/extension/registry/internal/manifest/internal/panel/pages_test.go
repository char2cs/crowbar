package panel_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/panel"
)

type testCheckPagesCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckPages(t *testing.T) {
	tests := []testCheckPagesCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"tab without a title", func(m *document.Manifest) { m.Contributes.IDETabs[0].Title = "" }, "ide-tabs[0].title"},
		{"tab with a bad when", func(m *document.Manifest) { m.Contributes.IDETabs[0].When = "never" }, "ide-tabs[0].when"},
		{"tab entry outside ui", func(m *document.Manifest) { m.Contributes.IDETabs[0].Entry = "other/x.html" }, "ide-tabs[0].entry"},
		{"view with a bad for", func(m *document.Manifest) {
			m.Contributes.Views = []document.View{{ID: "v", Entry: "ui/index.html", For: "space"}}
		}, "views[0].for"},
		{"two thread views", func(m *document.Manifest) {
			m.Contributes.Views = []document.View{{ID: "a", Entry: "ui/index.html", For: "thread"}, {ID: "b", Entry: "ui/index.html", For: "thread"}}
		}, "views"},
		{"sidebar without a title", func(m *document.Manifest) { m.Contributes.Sidebars[0].Title = "" }, "sidebars[0].title"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckPagesCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := panel.CheckPages(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
