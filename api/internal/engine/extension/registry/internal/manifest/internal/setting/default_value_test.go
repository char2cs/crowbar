package setting_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
)

type testDefaultValueCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckDefaultValues(t *testing.T) {
	tests := []testDefaultValueCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"default of the wrong type", func(m *document.Manifest) { m.Contributes.Settings[0].Default = "text" }, "settings[0].default"},
		{"a number default", func(m *document.Manifest) {
			m.Contributes.Settings[0].Type, m.Contributes.Settings[0].Default = "number", 4
		}, ""},
		{"a string given as a number", func(m *document.Manifest) {
			m.Contributes.Settings[0].Type, m.Contributes.Settings[0].Default = "number", "four"
		}, "settings[0].default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDefaultValueCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := setting.Check(parsed.ID, parsed.Contributes.Settings)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
