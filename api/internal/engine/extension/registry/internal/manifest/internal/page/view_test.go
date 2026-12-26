package page_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
)

type testCheckViewsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckViews(t *testing.T) {
	tests := []testCheckViewsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"view with a bad for", func(m *document.Manifest) {
			m.Contributes.Views = []page.View{{ID: "v", Entry: "ui/index.html", For: "space"}}
		}, "views[0].for"},
		{"two thread views", func(m *document.Manifest) {
			m.Contributes.Views = []page.View{{ID: "a", Entry: "ui/index.html", For: "thread"}, {ID: "b", Entry: "ui/index.html", For: "thread"}}
		}, "views"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckViewsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := page.CheckViews(listing(parsed), parsed.Contributes.Views)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

type testCheckSettingsPageCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckSettingsPage(t *testing.T) {
	tests := []testCheckSettingsPageCase{
		{"no settings page", func(m *document.Manifest) { m.Contributes.SettingsPage = "" }, ""},
		{"settings page outside ui", func(m *document.Manifest) { m.Contributes.SettingsPage = "other/x.html" }, "settings-page"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckSettingsPageCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := page.CheckSettingsPage(listing(parsed), parsed.Contributes.SettingsPage)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
