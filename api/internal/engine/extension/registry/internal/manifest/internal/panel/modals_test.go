package panel_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/panel"
)

type testCheckModalsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckModals(t *testing.T) {
	tests := []testCheckModalsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"missing title", func(m *document.Manifest) { m.Contributes.Modals[0].Title = "" }, "modals[0].title"},
		{"bad size", func(m *document.Manifest) { m.Contributes.Modals[0].Size = "huge" }, "modals[0].size"},
		{"entry outside ui", func(m *document.Manifest) { m.Contributes.Modals[0].Entry = "other/x.html" }, "modals[0].entry"},
		{"repeated id", func(m *document.Manifest) { m.Contributes.Modals[1].ID = m.Contributes.Modals[0].ID }, "modals"},
		{"settings page outside ui", func(m *document.Manifest) { m.Contributes.SettingsPage = "other/x.html" }, "settings-page"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckModalsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := panel.CheckModals(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
