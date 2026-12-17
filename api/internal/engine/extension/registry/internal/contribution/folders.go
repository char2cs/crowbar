package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Folders struct {
	Owner       bool
	Rename      string
	Icon        string
	IconSources []IconSource
	Remove      string
}

func folders(
	declared manifest.FolderContribution,
) Folders {
	return Folders{
		Owner:       declared.Owner,
		Rename:      declared.Rename,
		Icon:        declared.Icon,
		IconSources: each(declared.IconSources, iconSource),
		Remove:      declared.Remove,
	}
}

func iconSource(
	declared manifest.IconSource,
) IconSource {
	return IconSource{ID: declared.ID, Label: declared.Label, Icon: declared.Icon}
}
