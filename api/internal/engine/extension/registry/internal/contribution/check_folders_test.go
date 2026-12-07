package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckFolders(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "icon source without label", change: func(s *contribution.Set) { s.Folders.IconSources[0].Label = "" }, key: "contributes.folders.icon-sources[0].label"},
		{name: "icon source without icon", change: func(s *contribution.Set) { s.Folders.IconSources[0].Icon = "" }, key: "contributes.folders.icon-sources[0].icon"},
		{name: "duplicate icon source", change: func(s *contribution.Set) {
			s.Folders.IconSources = append(s.Folders.IconSources, s.Folders.IconSources[0])
		}, key: "contributes.folders.icon-sources"},
	})
}
