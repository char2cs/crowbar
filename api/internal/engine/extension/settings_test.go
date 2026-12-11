package extension_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const demoSetting = "contributes:\n  settings:\n    - { key: demo.compact, section: Demo, title: Compact, description: Denser rows, type: boolean, default: false, scope: global }\n"

func withSettings(
	manifest string,
) string {
	return strings.Replace(manifest, "contributes:\n", demoSetting, 1)
}

func installEdited(
	t *testing.T,
	r *rig,
	edit func(manifest string) string,
) {
	t.Helper()
	if edit == nil {
		return
	}
	_, err := r.ext.Install(context.Background(), packageAt(t, demoVersion, edit))
	require.NoError(t, err)
}

func TestInstalledAndSettings(t *testing.T) {
	tests := []struct {
		name          string
		edit          func(manifest string) string
		wantInstalled []domain.ExtensionID
		wantSettings  []registry.Setting
	}{
		{"nothing installed lists nothing", nil, nil, nil},
		{
			"an installed extension lists its declared settings",
			withSettings,
			[]domain.ExtensionID{demoID},
			[]registry.Setting{{Key: "demo.compact", Section: "Demo", Title: "Compact", Description: "Denser rows", Type: "boolean", Default: false, Scope: "global"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			installEdited(t, r, tt.edit)

			assert.Equal(t, tt.wantInstalled, r.ext.Installed())
			assert.Equal(t, tt.wantSettings, r.ext.Settings(demoID))
		})
	}
}
