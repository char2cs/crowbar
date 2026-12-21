package setting_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
)

type testCheckToolsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckTools(t *testing.T) {
	tests := []testCheckToolsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"bad name", func(m *document.Manifest) { m.Contributes.Tools[0].Name = "Bad-Name" }, "tools[0].name"},
		{"missing description", func(m *document.Manifest) { m.Contributes.Tools[0].Description = "" }, "tools[0].description"},
		{"schema outside tools", func(m *document.Manifest) { m.Contributes.Tools[0].Schema = "other/x.schema.json" }, "tools[0].schema"},
		{"schema not listed", func(m *document.Manifest) { m.Contributes.Tools[0].Schema = "tools/missing.schema.json" }, "tools[0].schema"},
		{"repeated name", func(m *document.Manifest) { m.Contributes.Tools[1].Name = m.Contributes.Tools[0].Name }, "tools"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckToolsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := setting.CheckTools(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
