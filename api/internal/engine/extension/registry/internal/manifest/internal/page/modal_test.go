package page_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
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

	err := page.CheckModals(listing(parsed), parsed.Contributes.Modals)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func TestModalIDs(t *testing.T) {
	assert.Equal(t, []string{"m", "n"}, page.ModalIDs([]page.Modal{{ID: "m"}, {ID: "n"}}))
	assert.Empty(t, page.ModalIDs(nil))
}
