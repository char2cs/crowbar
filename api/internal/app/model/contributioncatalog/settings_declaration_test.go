package contributioncatalog_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestSettingsDeclarationOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		settings []registry.Setting
		page     string
		want     string
	}{
		{name: "nothing declared", want: `{"settings":[],"settingsPage":""}`},
		{
			name:     "a setting and a page",
			settings: []registry.Setting{{Key: "demo.on", Section: "Demo", Title: "On", Description: "d", Type: "boolean", Default: true, Scope: "space"}},
			page:     "ui/index.html#settings",
			want: `{"settings":[{"key":"demo.on","section":"Demo","title":"On","description":"d","type":"boolean",
				"default":true,"scope":"space"}],"settingsPage":"ui/index.html#settings"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(contributioncatalog.SettingsDeclarationOf(tc.settings, tc.page))

			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}
