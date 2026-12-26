package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		declared manifest.FolderContribution
		want     folder.Contribution
	}{
		{"empty", manifest.FolderContribution{}, folder.Contribution{}},
		{
			"owner with sources",
			manifest.FolderContribution{Owner: true, Rename: "r", Icon: "i", Remove: "x", IconSources: []manifest.IconSource{{ID: "s", Label: "S", Icon: "si"}}},
			folder.Contribution{Owner: true, Rename: "r", Icon: "i", Remove: "x", IconSources: []folder.IconSource{{ID: "s", Label: "S", Icon: "si"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, folder.From(tt.declared))
		})
	}
}
