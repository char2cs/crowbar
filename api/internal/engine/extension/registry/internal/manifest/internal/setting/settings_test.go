package setting_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
)

func valid(
	t *testing.T,
) (
	parsed document.Manifest,
) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/git.yaml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &parsed))
	return parsed
}

func requireRejected(
	t *testing.T,
	err error,
	key string,
) {
	t.Helper()
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Contains(t, bad.Key, key)
}

type testCheckSettingsCase struct {
	name   string
	change func(*document.Manifest)
	key    string
}

func TestCheckSettings(t *testing.T) {
	tests := []testCheckSettingsCase{
		{"valid", func(*document.Manifest) {}, ""},
		{"key outside the extension", func(m *document.Manifest) { m.Contributes.Settings[0].Key = "other.key" }, "settings[0].key"},
		{"missing title", func(m *document.Manifest) { m.Contributes.Settings[0].Title = "" }, "settings[0].title"},
		{"default of the wrong type", func(m *document.Manifest) { m.Contributes.Settings[0].Default = "text" }, "settings[0].default"},
		{"bad type", func(m *document.Manifest) { m.Contributes.Settings[0].Type = "list" }, "settings[0]"},
		{"bad scope", func(m *document.Manifest) { m.Contributes.Settings[0].Scope = "world" }, "settings[0].scope"},
		{"repeated key", func(m *document.Manifest) { m.Contributes.Settings[1].Key = m.Contributes.Settings[0].Key }, "settings"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckSettingsCase) run(
	t *testing.T,
) {
	parsed := valid(t)
	tt.change(&parsed)

	err := setting.CheckSettings(parsed)

	if tt.key == "" {
		require.NoError(t, err)
		return
	}
	requireRejected(t, err, tt.key)
}
