package page_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
)

type testCheckSidebarsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckSidebars(t *testing.T) {
	tests := []testCheckSidebarsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"sidebar without a title", func(m *document.Manifest) { m.Contributes.Sidebars[0].Title = "" }, "sidebars[0].title"},
		{"sidebar for folders", func(m *document.Manifest) { m.Contributes.Sidebars[0].When = "folder" }, ""},
		{"sidebar with an unknown when", func(m *document.Manifest) { m.Contributes.Sidebars[0].When = "later" }, "sidebars[0].when"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckSidebarsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := page.CheckSidebars(listing(parsed), parsed.Contributes.Sidebars)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}

func TestSidebarIDs(t *testing.T) {
	assert.Equal(t, []string{"s"}, page.SidebarIDs([]page.Sidebar{{ID: "s"}}))
}
