package page_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
)

type testCheckRenderersCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckRenderers(t *testing.T) {
	tests := []testCheckRenderersCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"missing lang", func(m *document.Manifest) {
			m.Contributes.BlockRenderers = []page.BlockRenderer{{Entry: "ui/index.html"}}
		}, "block-renderers[0].lang"},
		{"entry outside ui", func(m *document.Manifest) {
			m.Contributes.BlockRenderers = []page.BlockRenderer{{Lang: "diff", Entry: "other/x.html"}}
		}, "block-renderers[0].entry"},
		{"repeated lang", func(m *document.Manifest) {
			m.Contributes.BlockRenderers = []page.BlockRenderer{{Lang: "diff", Entry: "ui/index.html"}, {Lang: "diff", Entry: "ui/index.html"}}
		}, "block-renderers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckRenderersCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := page.CheckRenderers(listing(parsed), parsed.Contributes.BlockRenderers)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
