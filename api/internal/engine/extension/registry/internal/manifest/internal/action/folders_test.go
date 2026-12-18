package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
)

func TestCheckFolders(t *testing.T) {
	tests := []struct {
		name   string
		change func(*document.Manifest)
		key    string
	}{
		{"valid", func(*document.Manifest) {}, ""},
		{"icon source without a label", func(m *document.Manifest) { m.Contributes.Folders.IconSources[0].Label = "" }, "icon-sources[0].label"},
		{"repeated icon source", func(m *document.Manifest) {
			m.Contributes.Folders.IconSources = append(m.Contributes.Folders.IconSources, m.Contributes.Folders.IconSources[0])
		}, "icon-sources"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed := valid(t)
			tt.change(&parsed)

			err := action.CheckFolders(parsed)

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			requireRejected(t, err, tt.key)
		})
	}
}
